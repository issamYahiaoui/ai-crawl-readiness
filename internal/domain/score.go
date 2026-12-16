package domain

import "math"

type definition struct {
	title  string
	weight int
}

// definitions holds every check's title and weight. Weights add up to 100, so the
// score reads as a percentage. ADR 0003 explains the split.
var definitions = map[CheckID]definition{
	CheckPageAccess:       {"Page is reachable and indexable", 10},
	CheckRobotsAnswer:     {"robots.txt lets answer engines in", 25},
	CheckRobotsTraining:   {"robots.txt and training crawlers", 5},
	CheckSitemap:          {"Sitemap", 10},
	CheckCanonical:        {"Canonical URL and hreflang", 5},
	CheckTextWithoutJS:    {"Text present without JavaScript", 25},
	CheckJSONLD:           {"JSON-LD structured data", 5},
	CheckLLMsTxt:          {"llms.txt", 5},
	CheckQuestionHeadings: {"Question-style headings", 5},
	CheckVisibleDates:     {"Visible dates", 5},
}

// CheckOrder is the order checks appear in reports.
var CheckOrder = []CheckID{
	CheckPageAccess, CheckRobotsAnswer, CheckRobotsTraining, CheckSitemap, CheckCanonical,
	CheckTextWithoutJS, CheckJSONLD, CheckLLMsTxt, CheckQuestionHeadings, CheckVisibleDates,
}

func definitionOf(id CheckID) definition {
	return definitions[id]
}

// Score returns the weighted score from 0 to 100: a pass earns the full weight,
// a warn half of it, a fail nothing. Results are normalised by the weights present.
func Score(results []Result) int {
	var earned, total float64
	for _, r := range results {
		earned += float64(r.Weight) * r.Status.credit()
		total += float64(r.Weight)
	}
	if total == 0 {
		return 0
	}
	return int(math.Round(100 * earned / total))
}
