package domain

import "testing"

func TestRobotsAllowed(t *testing.T) {
	body := "\uFEFFUser-agent: *\nDisallow: /private/\nAllow: /private/public$\n\n" +
		"user-agent: GPTBot   # OpenAI\nuser-agent: CCBot\nDisallow: /\n\n" +
		"User-agent: ClaudeBot\nDisallow: /*.pdf$\nAllow: /\n\n" +
		"User-agent: PerplexityBot\nDisallow:\n\n" +
		"Sitemap: https://example.com/sitemap.xml\n"
	r := ParseRobots(body)
	cases := []struct {
		agent, path    string
		allowed, named bool
	}{
		{"Googlebot", "/", true, false},
		{"Googlebot", "/private/x", false, false},
		{"Googlebot", "/private/public", true, false},
		{"Googlebot", "/private/publicity", false, false},
		{"gptbot", "/", false, true},
		{"CCBot", "/anything", false, true},
		{"ClaudeBot", "/doc.pdf", false, true},
		{"ClaudeBot", "/doc.pdf?x=1", true, true},
		{"ClaudeBot", "/private/x", true, true},
		{"PerplexityBot", "/private/x", true, true},
		{"GPTBot", "/robots.txt", true, true},
	}
	for _, c := range cases {
		allowed, named := r.Allowed(c.agent, c.path)
		if allowed != c.allowed || named != c.named {
			t.Errorf("Allowed(%q, %q) = %v, %v; want %v, %v", c.agent, c.path, allowed, named, c.allowed, c.named)
		}
	}
	if len(r.Sitemaps) != 1 || r.Sitemaps[0] != "https://example.com/sitemap.xml" {
		t.Errorf("Sitemaps = %v", r.Sitemaps)
	}
}

func TestRobotsLongestMatchAndTies(t *testing.T) {
	r := ParseRobots("User-agent: *\nDisallow: /a\nAllow: /a\nDisallow: /b/*/c\nAllow: /b/x\n")
	if ok, _ := r.Allowed("x", "/a/page"); !ok {
		t.Error("equal-length allow should win a tie")
	}
	if ok, _ := r.Allowed("x", "/b/x/c"); ok {
		t.Error("longer wildcard disallow should win over shorter allow")
	}
	if ok, _ := r.Allowed("x", "/b/y/d"); !ok {
		t.Error("unmatched path should be allowed")
	}
}

func TestRobotsGroupsMergeAndIgnoreJunk(t *testing.T) {
	r := ParseRobots("garbage line\nDisallow: /orphan\nUser-agent: a\nDisallow: /one\nCrawl-delay: 5\nUser-agent: b\nDisallow: /two\n\nUser-agent: a\nDisallow: /three\n")
	for _, path := range []string{"/one", "/three"} {
		if ok, _ := r.Allowed("a", path); ok {
			t.Errorf("a should be blocked from %s", path)
		}
	}
	if ok, _ := r.Allowed("a", "/two"); !ok {
		t.Error("b's rule must not apply to a")
	}
	if ok, _ := r.Allowed("z", "/orphan"); !ok {
		t.Error("a rule before any user-agent line is ignored")
	}
}

func TestMatchPattern(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"/", "/x", true},
		{"/*", "/", true},
		{"/x$", "/x", true},
		{"/x$", "/xy", false},
		{"*.php", "/a/b.php", true},
		{"/a*b*c", "/a-b-c", true},
		{"/a*b*c", "/a-c-b", false},
		{"/a*c$", "/abcd", false},
		{"/a*c$", "/abc", true},
	}
	for _, c := range cases {
		if got := matchPattern(c.pattern, c.path); got != c.want {
			t.Errorf("matchPattern(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestRobotsCheckStatuses(t *testing.T) {
	cases := []struct {
		name             string
		res              Fetched
		answer, training Status
	}{
		{"missing", Fetched{Status: 404}, StatusPass, StatusPass},
		{"forbidden", Fetched{Status: 403}, StatusPass, StatusPass},
		{"server error", Fetched{Status: 503}, StatusFail, StatusWarn},
		{"network error", Fetched{Err: "timeout"}, StatusWarn, StatusWarn},
		{"open", Fetched{Status: 200, Body: []byte("User-agent: *\nAllow: /\n")}, StatusPass, StatusPass},
		{"all blocked", Fetched{Status: 200, Body: []byte("User-agent: *\nDisallow: /\n")}, StatusFail, StatusWarn},
		{"training blocked", Fetched{Status: 200, Body: []byte("User-agent: GPTBot\nDisallow: /\n")}, StatusPass, StatusWarn},
		{"one answer engine blocked", Fetched{Status: 200, Body: []byte("User-agent: PerplexityBot\nDisallow: /\n")}, StatusWarn, StatusPass},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			answer, training := RobotsCheck(c.res, "/")
			if answer.Status != c.answer || training.Status != c.training {
				t.Errorf("got %s/%s, want %s/%s (%s)", answer.Status, training.Status, c.answer, c.training, answer.Summary)
			}
			if answer.ID != CheckRobotsAnswer || training.ID != CheckRobotsTraining {
				t.Error("wrong check ids")
			}
		})
	}
}

func TestRobotsCheckEvidence(t *testing.T) {
	answer, _ := RobotsCheck(Fetched{Status: 200, Body: []byte("User-agent: *\nDisallow: /\nUser-agent: Googlebot\nAllow: /\nUser-agent: PerplexityBot\nDisallow: /\n")}, "/")
	if answer.Evidence[0] != "allowed to fetch /: Googlebot" {
		t.Errorf("allowed line: %q", answer.Evidence[0])
	}
	want := map[string]bool{"blocked PerplexityBot (Perplexity) by its own group": true, "blocked Bingbot (Bing, feeds Copilot) by the * group": true}
	found := 0
	for _, e := range answer.Evidence {
		if want[e] {
			found++
		}
	}
	if found != len(want) {
		t.Errorf("evidence %v", answer.Evidence)
	}
}
