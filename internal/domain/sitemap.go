package domain

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Sitemap is a parsed sitemap: either a list of page URLs or an index of sitemaps.
type Sitemap struct {
	Index bool
	Locs  []string
}

type sitemapXML struct {
	XMLName xml.Name
	URLs    []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

// maxSitemapBytes caps a decompressed sitemap at the 50 MiB the protocol allows.
const maxSitemapBytes = 50 << 20

// ErrNotSitemap is returned for XML that is neither a urlset nor a sitemapindex.
var ErrNotSitemap = errors.New("not a urlset or sitemapindex document")

// ParseSitemap parses a sitemap, gzip-compressed or not.
func ParseSitemap(body []byte) (Sitemap, error) {
	if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return Sitemap{}, fmt.Errorf("gzip: %w", err)
		}
		body, err = io.ReadAll(io.LimitReader(zr, maxSitemapBytes))
		if err != nil {
			return Sitemap{}, fmt.Errorf("gzip: %w", err)
		}
	}
	var doc sitemapXML
	if err := xml.Unmarshal(body, &doc); err != nil {
		return Sitemap{}, fmt.Errorf("xml: %w", err)
	}
	switch doc.XMLName.Local {
	case "urlset":
		return Sitemap{Locs: locs(doc.URLs)}, nil
	case "sitemapindex":
		return Sitemap{Index: true, Locs: locs(doc.Sitemaps)}, nil
	default:
		return Sitemap{}, ErrNotSitemap
	}
}

func locs(entries []struct {
	Loc string `xml:"loc"`
}) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if loc := strings.TrimSpace(e.Loc); loc != "" {
			out = append(out, loc)
		}
	}
	return out
}

// SitemapCheck grades the sitemap responses. declared says whether the URLs came
// from robots.txt Sitemap lines (true) or from the /sitemap.xml fallback (false).
func SitemapCheck(responses []Fetched, declared bool, pageURL string) Result {
	if len(responses) == 0 {
		return newResult(CheckSitemap, StatusFail, "no sitemap declared in robots.txt and none at /sitemap.xml")
	}
	var evidence []string
	for _, res := range responses {
		sm, err := sitemapFrom(res)
		if err != nil {
			evidence = append(evidence, fmt.Sprintf("%s: %v", res.URL, err))
			continue
		}
		evidence = append(evidence, describeSitemap(res.URL, sm, pageURL)...)
		if !declared {
			return newResult(CheckSitemap, StatusWarn, "sitemap found at /sitemap.xml but not declared in robots.txt", evidence...)
		}
		return newResult(CheckSitemap, StatusPass, "sitemap declared in robots.txt and readable", evidence...)
	}
	if declared {
		return newResult(CheckSitemap, StatusFail, "robots.txt declares a sitemap, but none could be read", evidence...)
	}
	return newResult(CheckSitemap, StatusFail, "no sitemap declared in robots.txt and none at /sitemap.xml", evidence...)
}

func sitemapFrom(res Fetched) (Sitemap, error) {
	if res.Err != "" {
		return Sitemap{}, errors.New(res.Err)
	}
	if !res.OK() {
		return Sitemap{}, fmt.Errorf("HTTP %d", res.Status)
	}
	sm, err := ParseSitemap(res.Body)
	if err != nil {
		return Sitemap{}, err
	}
	if len(sm.Locs) == 0 {
		return Sitemap{}, errors.New("sitemap lists no URLs")
	}
	return sm, nil
}

func describeSitemap(url string, sm Sitemap, pageURL string) []string {
	if sm.Index {
		return []string{fmt.Sprintf("%s: sitemap index with %d sitemaps", url, len(sm.Locs))}
	}
	out := []string{fmt.Sprintf("%s: %d URLs", url, len(sm.Locs))}
	for _, loc := range sm.Locs {
		if sameURL(loc, pageURL) {
			return append(out, "the checked page is listed")
		}
	}
	return append(out, "the checked page is not listed in this sitemap")
}

func sameURL(a, b string) bool {
	return strings.TrimSuffix(a, "/") == strings.TrimSuffix(b, "/")
}
