package main

import (
	"strings"
	"testing"
)

func TestProfileFromMapUnwrapsSkillEnvelope(t *testing.T) {
	payload := map[string]any{
		"brief_draft": map[string]any{"audience": "Local business owners"},
		"profile": map[string]any{
			"company":      "Acme Local",
			"website":      "https://acme.example",
			"description":  "Local search platform.",
			"topics":       []any{"local search", "small business"},
			"competitors":  []any{"BrightLocal"},
			"search_terms": []any{"local search"},
			"feed_urls":    []any{"https://example.com/feed.xml"},
			"x_news":       map[string]any{"enabled": true},
			"x_trends":     map[string]any{"mode": "none", "woeids": []any{}, "locations": []any{}},
		},
		"feed_rationale": []any{map[string]any{"feed": "https://example.com/feed.xml"}},
		"run_commands":   map[string]any{"profile_relevance": "newsjack detector run --profile profile.json --save"},
		"missing_inputs": []any{},
	}
	profile := profileFromMap(payload)
	if profile.Company != "Acme Local" || profile.Description != "Local search platform." {
		t.Fatalf("unexpected company/description: %#v", profile)
	}
	if len(profile.Topics) != 2 || profile.Topics[0] != "local search" {
		t.Fatalf("topics=%v", profile.Topics)
	}
	if len(profile.Competitors) != 1 || profile.Competitors[0] != "BrightLocal" {
		t.Fatalf("competitors=%v", profile.Competitors)
	}
	if len(profile.SearchTerms) != 1 || profile.SearchTerms[0] != "local search" {
		t.Fatalf("search_terms=%v", profile.SearchTerms)
	}
	if len(profile.FeedURLs) != 1 || profile.FeedURLs[0] != "https://example.com/feed.xml" {
		t.Fatalf("feed_urls=%v", profile.FeedURLs)
	}
	if stringValue(profile.Raw["website"]) != "https://acme.example" {
		t.Fatalf("raw profile should be the nested object: %#v", profile.Raw)
	}
}

func TestProfileFromMapSupportsFlatAndMissingProfiles(t *testing.T) {
	flat := profileFromMap(map[string]any{
		"client":          "Flat Co",
		"beats":           []any{"coffee supply chain"},
		"competitors":     []any{"Bean Co"},
		"queries":         []any{"coffee supply chain"},
		"feeds":           []any{"https://example.com/flat.xml"},
		"x_news":          map[string]any{"enabled": false},
		"expertise":       []any{"roasting"},
		"do_not_newsjack": []any{"politics"},
	})
	if flat.Company != "Flat Co" || flat.Topics[0] != "coffee supply chain" || flat.SearchTerms[0] != "coffee supply chain" || flat.FeedURLs[0] != "https://example.com/flat.xml" {
		t.Fatalf("flat profile did not parse: %#v", flat)
	}
	if flat.XNews["enabled"] != false || len(flat.Standing) != 1 || len(flat.Exclusions) != 1 {
		t.Fatalf("flat aliases did not parse: %#v", flat)
	}

	// Top-level flat fields win when an envelope also carries a profile object.
	both := profileFromMap(map[string]any{
		"topics":  []any{"top level topic"},
		"profile": map[string]any{"topics": []any{"nested topic"}},
	})
	if len(both.Topics) != 1 || both.Topics[0] != "top level topic" {
		t.Fatalf("top-level profile fields should take precedence: %v", both.Topics)
	}

	// Missing or malformed nested profile yields an empty profile, not a panic.
	for _, payload := range []map[string]any{
		{"brief_draft": map[string]any{"audience": "Owner"}},
		{"profile": "not-an-object"},
		nil,
	} {
		profile := profileFromMap(payload)
		if profile.hasUsableSources() {
			t.Fatalf("payload %#v should have no usable sources: %#v", payload, profile)
		}
	}
}

func TestProfileFromMapRejectsMalformedSourceValues(t *testing.T) {
	cases := []struct {
		name    string
		payload map[string]any
	}{
		{"nested feed_urls boolean", map[string]any{"profile": map[string]any{"feed_urls": false}}},
		{"nested topics number", map[string]any{"profile": map[string]any{"topics": 12}}},
		{"nested competitors boolean", map[string]any{"profile": map[string]any{"competitors": true}}},
		{"nested search_terms number", map[string]any{"profile": map[string]any{"search_terms": 2.5}}},
		{"flat feed_urls boolean", map[string]any{"feed_urls": false}},
		{"flat all malformed", map[string]any{"topics": 1, "competitors": true, "search_terms": 2.5, "feed_urls": false}},
		{"alias beats boolean", map[string]any{"profile": map[string]any{"beats": false}}},
		{"alias queries number", map[string]any{"profile": map[string]any{"queries": 9}}},
		{"alias feeds boolean", map[string]any{"profile": map[string]any{"feeds": true}}},
		{"alias rss_feeds number", map[string]any{"profile": map[string]any{"rss_feeds": 0}}},
		{"list containing boolean", map[string]any{"profile": map[string]any{"topics": []any{"local search", false}}}},
		{"list containing number", map[string]any{"profile": map[string]any{"feed_urls": []any{"https://example.com/feed.xml", 7}}}},
		{"list containing object", map[string]any{"profile": map[string]any{"competitors": []any{map[string]any{"name": "BrightLocal"}}}}},
		{"flat list containing boolean", map[string]any{"search_terms": []any{true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			profile := profileFromMap(tc.payload)
			if profile.hasUsableSources() {
				t.Fatalf("payload %#v should be unusable, got %#v", tc.payload, profile)
			}
			if len(profile.Topics) != 0 || len(profile.Competitors) != 0 || len(profile.SearchTerms) != 0 || len(profile.FeedURLs) != 0 {
				t.Fatalf("malformed source values should not be coerced: %#v", profile)
			}
		})
	}
}

func TestProfileFromMapPreservesSupportedSourceForms(t *testing.T) {
	cases := []struct {
		name        string
		payload     map[string]any
		topics      []string
		competitors []string
		searchTerms []string
		feedURLs    []string
	}{
		{
			name:     "nested feed-only string",
			payload:  map[string]any{"profile": map[string]any{"feed_urls": "https://example.com/feed.xml"}},
			feedURLs: []string{"https://example.com/feed.xml"},
		},
		{
			name:     "nested feed-only list",
			payload:  map[string]any{"profile": map[string]any{"feed_urls": []any{"https://example.com/feed.xml"}}},
			feedURLs: []string{"https://example.com/feed.xml"},
		},
		{
			name:    "flat comma-separated topics string",
			payload: map[string]any{"topics": "local search, small business"},
			topics:  []string{"local search", "small business"},
		},
		{
			name: "flat valid alias strings",
			payload: map[string]any{
				"beats":       "coffee supply chain",
				"competitors": "Bean Co",
				"queries":     "coffee, tea",
				"feeds":       "https://example.com/flat.xml",
			},
			topics:      []string{"coffee supply chain"},
			competitors: []string{"Bean Co"},
			searchTerms: []string{"coffee", "tea"},
			feedURLs:    []string{"https://example.com/flat.xml"},
		},
		{
			name: "malformed topics ignored beside valid feed",
			payload: map[string]any{"profile": map[string]any{
				"topics":    false,
				"feed_urls": []any{"https://example.com/feed.xml"},
			}},
			feedURLs: []string{"https://example.com/feed.xml"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			profile := profileFromMap(tc.payload)
			if !profile.hasUsableSources() {
				t.Fatalf("payload %#v should be usable: %#v", tc.payload, profile)
			}
			check := func(field string, got, want []string) {
				if strings.Join(got, "|") != strings.Join(want, "|") {
					t.Fatalf("%s=%v, want %v", field, got, want)
				}
			}
			check("topics", profile.Topics, tc.topics)
			check("competitors", profile.Competitors, tc.competitors)
			check("search_terms", profile.SearchTerms, tc.searchTerms)
			check("feed_urls", profile.FeedURLs, tc.feedURLs)
		})
	}
}

func TestProfileFromMapKeepsFlatDiscoverySourcesTogether(t *testing.T) {
	profile := profileFromMap(map[string]any{
		"topics": []any{"coffee"},
		"profile": map[string]any{
			"topics":       []any{"tea"},
			"search_terms": []any{"tea"},
			"feed_urls":    []any{"https://example.com/tea.xml"},
		},
	})
	if got := profile.queryTerms(); len(got) != 1 || got[0] != "coffee" {
		t.Fatalf("query terms = %v, want [coffee]", got)
	}
	if len(profile.FeedURLs) != 0 {
		t.Fatalf("nested feeds leaked into a flat profile: %v", profile.FeedURLs)
	}
}

func TestProfileFromMapPreservesTopLevelMetadataWithNestedProfile(t *testing.T) {
	mixed := profileFromMap(map[string]any{
		"company":     "Flat Co",
		"description": "Top description.",
		"profile": map[string]any{
			"description": "Nested description.",
			"topics":      []any{"coffee supply chain"},
			"feed_urls":   []any{"https://example.com/feed.xml"},
		},
	})
	if mixed.Company != "Flat Co" || mixed.Description != "Top description." {
		t.Fatalf("top-level metadata should survive nested unwrapping: %#v", mixed)
	}
	if len(mixed.Topics) != 1 || mixed.Topics[0] != "coffee supply chain" || len(mixed.FeedURLs) != 1 {
		t.Fatalf("nested fields should be parsed alongside top-level metadata: %#v", mixed)
	}
	if stringValue(mixed.Raw["company"]) != "Flat Co" || stringValue(mixed.Raw["description"]) != "Top description." {
		t.Fatalf("raw profile should retain top-level metadata: %#v", mixed.Raw)
	}

	clientAlias := profileFromMap(map[string]any{
		"client":  "Top Client Co",
		"profile": map[string]any{"competitors": []any{"Bean Co"}},
	})
	if clientAlias.Company != "Top Client Co" || len(clientAlias.Competitors) != 1 {
		t.Fatalf("top-level client alias should be retained with nested sources: %#v", clientAlias)
	}

	precedence := profileFromMap(map[string]any{
		"company": "Top Co",
		"profile": map[string]any{
			"company": "Nested Co",
			"topics":  []any{"coffee"},
		},
	})
	if precedence.Company != "Top Co" {
		t.Fatalf("top-level company should win when both levels define it: %q", precedence.Company)
	}
	if len(precedence.Topics) != 1 || precedence.Topics[0] != "coffee" {
		t.Fatalf("nested fields should still parse when company uses top-level precedence: %#v", precedence)
	}

	nestedOnly := profileFromMap(map[string]any{
		"profile": map[string]any{
			"company": "Nested Co",
			"topics":  []any{"coffee"},
		},
	})
	if nestedOnly.Company != "Nested Co" || len(nestedOnly.Topics) != 1 {
		t.Fatalf("nested company should be used when top level has none: %#v", nestedOnly)
	}
	if nestedOnly.Description != "" {
		t.Fatalf("description unexpectedly set: %q", nestedOnly.Description)
	}

	// Nested x_news/x_trends apply when absent at the top level, while top-level wins.
	configMix := profileFromMap(map[string]any{
		"x_news": map[string]any{"enabled": false},
		"profile": map[string]any{
			"topics":   []any{"coffee"},
			"x_news":   map[string]any{"enabled": true},
			"x_trends": map[string]any{"mode": "location"},
		},
	})
	if configMix.XNews["enabled"] != false || configMix.XTrends["mode"] != "location" {
		t.Fatalf("x_news/x_trends resolution mismatch: x_news=%#v x_trends=%#v", configMix.XNews, configMix.XTrends)
	}
}
