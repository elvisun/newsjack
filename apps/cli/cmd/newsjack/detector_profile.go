package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

type monitorProfile struct {
	Company      string
	Description  string
	Topics       []string
	Competitors  []string
	SearchTerms  []string
	FeedURLs     []string
	XNews        map[string]any
	XTrends      map[string]any
	Spokespeople []string
	Standing     []string
	Exclusions   []string
	Raw          map[string]any
}

func defaultProfile() monitorProfile {
	return monitorProfile{
		Topics:       []string{},
		Competitors:  []string{},
		SearchTerms:  []string{},
		FeedURLs:     []string{},
		Spokespeople: []string{},
		Standing:     []string{},
		Exclusions:   []string{},
		XNews:        map[string]any{"enabled": true},
		XTrends:      map[string]any{"mode": "none", "woeids": []any{}, "locations": []any{}},
	}
}

func profileFromFile(path string) (monitorProfile, error) {
	data, err := os.ReadFile(expandPath(path))
	if err != nil {
		return monitorProfile{}, err
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		return monitorProfile{}, err
	}
	return profileFromMap(payload), nil
}

func profileFromMap(payload map[string]any) monitorProfile {
	nested, _ := payload["profile"].(map[string]any)
	p := defaultProfile()
	p.Raw = profilePayload(payload)
	p.Company = firstString(payload["company"], payload["client"], nested["company"], nested["client"])
	p.Description = firstString(payload["description"], nested["description"])
	p.readDiscoverySources(payload)
	if nested != nil && !p.hasUsableSources() {
		p.readDiscoverySources(nested)
	}
	p.XNews = profilePickDict(payload, nested, "x_news", map[string]any{"enabled": true})
	p.XTrends = profilePickDict(payload, nested, "x_trends", map[string]any{"mode": "none", "woeids": []any{}, "locations": []any{}})
	p.Spokespeople = profilePickList(stringListValue, payload, nested, "spokespeople", "experts")
	p.Standing = profilePickList(stringListValue, payload, nested, "standing", "expertise")
	p.Exclusions = profilePickList(stringListValue, payload, nested, "exclusions", "do_not_newsjack")
	return p
}

func (p *monitorProfile) readDiscoverySources(source map[string]any) {
	p.Topics = profileStringListValue(firstValue(source, "topics", "beats"))
	p.Competitors = profileStringListValue(firstValue(source, "competitors"))
	p.SearchTerms = profileStringListValue(firstValue(source, "search_terms", "queries"))
	p.FeedURLs = profileStringListValue(firstValue(source, "feed_urls", "feeds", "rss_feeds"))
}

// profilePayload returns the effective profile map, preserving top-level
// metadata while filling missing fields from a nested skill-envelope "profile"
// object. Top-level values win when both levels define the same key.
func profilePayload(payload map[string]any) map[string]any {
	nested, ok := payload["profile"].(map[string]any)
	if !ok {
		return payload
	}
	merged := make(map[string]any, len(payload)+len(nested))
	for k, v := range payload {
		if k != "profile" {
			merged[k] = v
		}
	}
	for k, v := range nested {
		current, exists := merged[k]
		if !exists || current == nil || stringValue(current) == "" {
			merged[k] = v
		}
	}
	return merged
}

func profilePickList(parse func(any) []string, top, nested map[string]any, keys ...string) []string {
	if values := parse(firstValue(top, keys...)); len(values) > 0 {
		return values
	}
	return parse(firstValue(nested, keys...))
}

func profilePickDict(top, nested map[string]any, key string, def map[string]any) map[string]any {
	if m, ok := top[key].(map[string]any); ok {
		return dictValue(m, def)
	}
	if m, ok := nested[key].(map[string]any); ok {
		return dictValue(m, def)
	}
	return dictValue(nil, def)
}

// profileStringListValue accepts only strings and lists of strings; booleans
// and numbers are rejected instead of being coerced into source values.
func profileStringListValue(v any) []string {
	switch x := v.(type) {
	case nil, string, []string:
		return stringListValue(v)
	case []any:
		for _, item := range x {
			if _, ok := item.(string); !ok {
				return emptyStrings()
			}
		}
		return stringListValue(x)
	default:
		return emptyStrings()
	}
}

func (p monitorProfile) hasUsableSources() bool {
	return len(p.Topics) > 0 || len(p.Competitors) > 0 || len(p.SearchTerms) > 0 || len(p.FeedURLs) > 0
}

func (p monitorProfile) queryTerms() []string {
	if len(p.SearchTerms) > 0 {
		return dedupeStrings(p.SearchTerms)
	}
	var out []string
	out = append(out, p.Topics...)
	for _, term := range p.Competitors {
		out = append(out, competitorQuery(term))
	}
	return dedupeStrings(out)
}

func (p monitorProfile) matchText() string {
	var parts []string
	parts = append(parts, p.Company, p.Description)
	parts = append(parts, p.Topics...)
	parts = append(parts, p.Competitors...)
	parts = append(parts, p.FeedURLs...)
	parts = append(parts, p.Spokespeople...)
	parts = append(parts, p.Standing...)
	return strings.TrimSpace(strings.Join(parts, " "))
}

func (p monitorProfile) publicDict() map[string]any {
	return map[string]any{
		"company":      nullableString(p.Company),
		"topics":       p.Topics,
		"competitors":  p.Competitors,
		"search_terms": p.SearchTerms,
		"feed_urls":    p.FeedURLs,
		"x_news":       p.XNews,
		"x_trends":     p.XTrends,
		"spokespeople": p.Spokespeople,
		"standing":     p.Standing,
		"exclusions":   p.Exclusions,
	}
}

func firstValue(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return nil
}

func firstString(values ...any) string {
	for _, v := range values {
		if s := stringValue(v); s != "" {
			return s
		}
	}
	return ""
}

func stringValue(v any) string {
	if v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	return s
}

func dictValue(v any, def map[string]any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		out := map[string]any{}
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	out := map[string]any{}
	for k, v := range def {
		out[k] = v
	}
	return out
}

func stringListValue(v any) []string {
	if v == nil {
		return emptyStrings()
	}
	switch x := v.(type) {
	case string:
		parts := regexp.MustCompile(`[,;\n]`).Split(x, -1)
		var out []string
		for _, part := range parts {
			if s := strings.TrimSpace(part); s != "" {
				out = append(out, s)
			}
		}
		return nonNilStrings(out)
	case []any:
		var out []string
		for _, item := range x {
			if m, ok := item.(map[string]any); ok {
				keys := make([]string, 0, len(m))
				for k := range m {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					if s := stringValue(m[k]); s != "" {
						out = append(out, s)
					}
				}
				continue
			}
			if s := stringValue(item); s != "" {
				out = append(out, s)
			}
		}
		return nonNilStrings(out)
	case []string:
		var out []string
		for _, item := range x {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return nonNilStrings(out)
	default:
		if s := stringValue(v); s != "" {
			return []string{s}
		}
		return emptyStrings()
	}
}

func competitorQuery(value string) string {
	term := strings.TrimSpace(value)
	if term == "" || strings.HasPrefix(term, `"`) || !strings.Contains(term, " ") {
		return term
	}
	return `"` + strings.ReplaceAll(term, `"`, `\"`) + `"`
}
