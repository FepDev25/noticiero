package domain

import (
	"net/url"
	"strings"
)

// MatchArticle uses explicit inclusion alternatives; any exclusion takes precedence.
func MatchArticle(rule Rule, a Article) bool {
	text := Fold(a.Title + " " + a.Excerpt)
	u, err := url.Parse(a.URL)
	path := ""
	if err == nil {
		path = Fold(u.Path)
	}
	contains := func(term string) bool { return strings.Contains(text, term) }
	topic := func(term string) bool {
		for _, v := range a.Topics {
			if Fold(strings.TrimSpace(v)) == term {
				return true
			}
		}
		return false
	}
	section := func(term string) bool { return strings.HasPrefix(term, "/") && strings.HasPrefix(path, term) }
	if anyValue(rule.ExcludeTerms, contains) || anyValue(rule.ExcludeTopics, topic) || anyValue(rule.ExcludePaths, section) {
		return false
	}
	if !hasValue(rule.Terms) && !hasValue(rule.Topics) && !hasValue(rule.Paths) {
		return true
	}
	return anyValue(rule.Terms, contains) || anyValue(rule.Topics, topic) || anyValue(rule.Paths, section)
}
func anyValue(values []string, match func(string) bool) bool {
	for _, value := range values {
		value = strings.TrimSpace(Fold(value))
		if value != "" && match(value) {
			return true
		}
	}
	return false
}
func hasValue(values []string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}
func (r Rule) Empty() bool {
	return !hasValue(r.Terms) && !hasValue(r.Topics) && !hasValue(r.Paths) && !hasValue(r.ExcludeTerms) && !hasValue(r.ExcludeTopics) && !hasValue(r.ExcludePaths)
}
