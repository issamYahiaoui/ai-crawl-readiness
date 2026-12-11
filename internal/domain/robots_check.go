package domain

import (
	"fmt"
	"strings"
)

// Crawler is an AI crawler or fetcher known by its robots.txt product token.
// UserAgent is the User-Agent header it sends, as its operator documents it; it
// is empty for a token that only controls how fetched pages are used and never
// fetches anything itself.
type Crawler struct {
	Token     string `json:"token"`
	Operator  string `json:"operator"`
	UserAgent string `json:"user_agent,omitempty"`
}

// AnswerCrawlers fetch pages to answer a user's question or to build the search index
// an answer engine cites. Blocking them keeps a site out of those answers.
var AnswerCrawlers = []Crawler{
	{"OAI-SearchBot", "OpenAI",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; OAI-SearchBot/1.0; +https://openai.com/searchbot"},
	{"ChatGPT-User", "OpenAI",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ChatGPT-User/1.0; +https://openai.com/bot"},
	{"Claude-SearchBot", "Anthropic",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; Claude-SearchBot/1.0; +https://www.anthropic.com)"},
	{"Claude-User", "Anthropic",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; Claude-User/1.0; +Claude-User@anthropic.com)"},
	{"PerplexityBot", "Perplexity",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)"},
	{"Perplexity-User", "Perplexity",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; Perplexity-User/1.0; +https://perplexity.ai/perplexity-user)"},
	{"Googlebot", "Google Search, feeds AI Overviews",
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"},
	{"Bingbot", "Bing, feeds Copilot",
		"Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)"},
	{"DuckAssistBot", "DuckDuckGo",
		"DuckAssistBot/1.2; (+http://duckduckgo.com/duckassistbot.html)"},
	{"MistralAI-User", "Mistral",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; MistralAI-User/1.0; +https://docs.mistral.ai/robots)"},
	{"meta-externalfetcher", "Meta",
		"meta-externalfetcher/1.1 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)"},
}

// TrainingCrawlers collect text for model training. Blocking them is a legitimate
// choice, so this check only warns.
var TrainingCrawlers = []Crawler{
	{"GPTBot", "OpenAI",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; GPTBot/1.0; +https://openai.com/gptbot)"},
	{"ClaudeBot", "Anthropic",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; ClaudeBot/1.0; +claudebot@anthropic.com)"},
	{"Google-Extended", "Google", ""},
	{"Applebot-Extended", "Apple", ""},
	{"CCBot", "Common Crawl",
		"CCBot/2.0 (https://commoncrawl.org/faq/)"},
	{"Bytespider", "ByteDance",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 11_0 like Mac OS X) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/43.0.7597.1164 Mobile Safari/537.36; Bytespider;bytespider@bytedance.com"},
	{"meta-externalagent", "Meta",
		"meta-externalagent/1.1 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)"},
	{"Amazonbot", "Amazon",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_1) AppleWebKit/600.2.5 (KHTML, like Gecko) Version/8.0.2 Safari/600.2.5 (Amazonbot/0.1; +https://developer.amazon.com/support/amazonbot)"},
}

// RobotsCheck turns a robots.txt response into the two robots checks.
func RobotsCheck(res Fetched, path string) (answer, training Result) {
	switch {
	case res.Err != "":
		msg := "robots.txt could not be fetched: " + res.Err
		return newResult(CheckRobotsAnswer, StatusWarn, msg), newResult(CheckRobotsTraining, StatusWarn, msg)
	case res.Status >= 400 && res.Status < 500:
		msg := fmt.Sprintf("no robots.txt (HTTP %d): every crawler is allowed", res.Status)
		return newResult(CheckRobotsAnswer, StatusPass, msg), newResult(CheckRobotsTraining, StatusPass, msg)
	case res.Status >= 500:
		msg := fmt.Sprintf("robots.txt returned HTTP %d: crawlers treat this as \"disallow everything\"", res.Status)
		return newResult(CheckRobotsAnswer, StatusFail, msg), newResult(CheckRobotsTraining, StatusWarn, msg)
	}
	robots := ParseRobots(string(res.Body))
	return crawlerCheck(CheckRobotsAnswer, robots, AnswerCrawlers, path, StatusFail),
		crawlerCheck(CheckRobotsTraining, robots, TrainingCrawlers, path, StatusWarn)
}

func crawlerCheck(id CheckID, robots Robots, crawlers []Crawler, path string, allBlocked Status) Result {
	var allowed, blocked []string
	for _, c := range crawlers {
		ok, named := robots.Allowed(c.Token, path)
		if ok {
			allowed = append(allowed, c.Token)
			continue
		}
		via := "by the * group"
		if named {
			via = "by its own group"
		}
		blocked = append(blocked, fmt.Sprintf("%s (%s) %s", c.Token, c.Operator, via))
	}
	var evidence []string
	if len(allowed) > 0 {
		evidence = append(evidence, fmt.Sprintf("allowed to fetch %s: %s", path, strings.Join(allowed, ", ")))
	}
	for _, b := range blocked {
		evidence = append(evidence, "blocked "+b)
	}
	switch {
	case len(blocked) == 0:
		return newResult(id, StatusPass, fmt.Sprintf("all %d crawlers may fetch %s", len(crawlers), path), evidence...)
	case len(blocked) == len(crawlers):
		return newResult(id, allBlocked, fmt.Sprintf("all %d crawlers are blocked from %s", len(crawlers), path), evidence...)
	default:
		return newResult(id, StatusWarn, fmt.Sprintf("%d of %d crawlers are blocked from %s", len(blocked), len(crawlers), path), evidence...)
	}
}
