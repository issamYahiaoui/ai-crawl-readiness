package domain

import (
	"fmt"
	"strings"
)

// Crawler is an AI crawler or fetcher known by its robots.txt product token.
type Crawler struct {
	Token    string `json:"token"`
	Operator string `json:"operator"`
}

// AnswerCrawlers fetch pages to answer a user's question or to build the search index
// an answer engine cites. Blocking them keeps a site out of those answers.
var AnswerCrawlers = []Crawler{
	{"OAI-SearchBot", "OpenAI"},
	{"ChatGPT-User", "OpenAI"},
	{"Claude-SearchBot", "Anthropic"},
	{"Claude-User", "Anthropic"},
	{"PerplexityBot", "Perplexity"},
	{"Perplexity-User", "Perplexity"},
	{"Googlebot", "Google Search, feeds AI Overviews"},
	{"Bingbot", "Bing, feeds Copilot"},
	{"DuckAssistBot", "DuckDuckGo"},
	{"MistralAI-User", "Mistral"},
	{"meta-externalfetcher", "Meta"},
}

// TrainingCrawlers collect text for model training. Blocking them is a legitimate
// choice, so this check only warns.
var TrainingCrawlers = []Crawler{
	{"GPTBot", "OpenAI"},
	{"ClaudeBot", "Anthropic"},
	{"Google-Extended", "Google"},
	{"Applebot-Extended", "Apple"},
	{"CCBot", "Common Crawl"},
	{"Bytespider", "ByteDance"},
	{"meta-externalagent", "Meta"},
	{"Amazonbot", "Amazon"},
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
