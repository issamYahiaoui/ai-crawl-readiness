package domain

import (
	"strings"
)

// Robots is a parsed robots.txt, following RFC 9309.
type Robots struct {
	groups   []robotsGroup
	Sitemaps []string
}

type robotsGroup struct {
	agents []string // lower-cased product tokens
	rules  []robotsRule
}

type robotsRule struct {
	allow   bool
	pattern string
}

// ParseRobots parses a robots.txt body. Unknown lines are ignored, as the RFC asks.
func ParseRobots(body string) Robots {
	var r Robots
	var current *robotsGroup
	lastWasAgent := false
	body = strings.TrimPrefix(body, "\uFEFF")
	for line := range strings.Lines(body) {
		key, value, ok := robotsLine(line)
		if !ok {
			continue
		}
		switch key {
		case "user-agent":
			if current == nil || !lastWasAgent {
				r.groups = append(r.groups, robotsGroup{})
				current = &r.groups[len(r.groups)-1]
			}
			current.agents = append(current.agents, strings.ToLower(value))
			lastWasAgent = true
			continue
		case "allow", "disallow":
			if current != nil {
				current.rules = append(current.rules, robotsRule{allow: key == "allow", pattern: value})
			}
		case "sitemap":
			if value != "" {
				r.Sitemaps = append(r.Sitemaps, value)
			}
		}
		lastWasAgent = false
	}
	return r
}

func robotsLine(line string) (key, value string, ok bool) {
	if i := strings.IndexByte(line, '#'); i >= 0 {
		line = line[:i]
	}
	key, value, ok = strings.Cut(line, ":")
	if !ok {
		return "", "", false
	}
	return strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value), true
}

// Allowed reports whether the crawler with the given product token may fetch path,
// and whether a group named the crawler explicitly (rather than through "*").
func (r Robots) Allowed(agent, path string) (allowed, named bool) {
	rules, named := r.rulesFor(strings.ToLower(agent))
	if path == "/robots.txt" {
		return true, named
	}
	return evaluate(rules, path), named
}

func (r Robots) rulesFor(agent string) ([]robotsRule, bool) {
	var specific, wildcard []robotsRule
	found := false
	for _, g := range r.groups {
		for _, a := range g.agents {
			switch a {
			case agent:
				specific = append(specific, g.rules...)
				found = true
			case "*":
				wildcard = append(wildcard, g.rules...)
			}
		}
	}
	if found {
		return specific, true
	}
	return wildcard, false
}

// evaluate applies the longest-match rule; on a tie, allow wins.
func evaluate(rules []robotsRule, path string) bool {
	bestLen, allowed := -1, true
	for _, rule := range rules {
		if rule.pattern == "" {
			continue // an empty Disallow allows everything
		}
		if !matchPattern(rule.pattern, path) {
			continue
		}
		n := len(rule.pattern)
		if n > bestLen || (n == bestLen && rule.allow) {
			bestLen, allowed = n, rule.allow
		}
	}
	return allowed
}

// matchPattern matches a robots path pattern with "*" wildcards and an optional
// trailing "$" anchor against path.
func matchPattern(pattern, path string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	pattern = strings.TrimSuffix(pattern, "$")
	parts := strings.Split(pattern, "*")
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}
	pos := len(parts[0])
	for i, part := range parts[1:] {
		last := i == len(parts)-2
		if last && anchored {
			return strings.HasSuffix(path[pos:], part)
		}
		j := strings.Index(path[pos:], part)
		if j < 0 {
			return false
		}
		pos += j + len(part)
	}
	return !anchored || pos == len(path)
}
