// Command crawlerdiff compares the embedded crawler list with the community list
// at github.com/ai-robots-txt/ai.robots.txt (its robots.json, keyed by crawler
// name) and prints the names that list has and ours does not, so a maintainer
// can decide which new bots belong here. It reports and never fails on a
// difference: many of those names are scrapers that answer no one's question.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/domain"
)

func main() {
	log.SetFlags(0)
	upstream := flag.String("upstream", "", "path to ai.robots.txt's robots.json")
	flag.Parse()
	if *upstream == "" {
		log.Fatal("crawlerdiff: -upstream is required")
	}
	data, err := os.ReadFile(*upstream)
	if err != nil {
		log.Fatalf("crawlerdiff: %v", err)
	}
	names, err := upstreamNames(data)
	if err != nil {
		log.Fatalf("crawlerdiff: %s: %v", *upstream, err)
	}
	ours := slices.Concat(domain.AnswerCrawlers, domain.TrainingCrawlers)
	report(os.Stdout, addedNames(names, ours), len(names))
}

// upstreamNames returns the keys of robots.json, which maps each crawler name to
// a description of it.
func upstreamNames(data []byte) ([]string, error) {
	var list map[string]json.RawMessage
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(list))
	for name := range list {
		names = append(names, name)
	}
	return names, nil
}

// addedNames lists, sorted, the upstream names that match no token in ours,
// ignoring case as robots.txt does.
func addedNames(upstream []string, ours []domain.Crawler) []string {
	known := map[string]bool{}
	for _, c := range ours {
		known[strings.ToLower(c.Token)] = true
	}
	var added []string
	for _, name := range upstream {
		if !known[strings.ToLower(name)] {
			added = append(added, name)
		}
	}
	slices.SortFunc(added, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return added
}

func report(w io.Writer, added []string, upstreamCount int) {
	if len(added) == 0 {
		fmt.Fprintf(w, "every one of the %d names in ai.robots.txt is in crawlers.json\n", upstreamCount)
		return
	}
	fmt.Fprintf(w, "%d of the %d names in ai.robots.txt are not in crawlers.json:\n", len(added), upstreamCount)
	for _, name := range added {
		fmt.Fprintf(w, "  %s\n", name)
	}
}
