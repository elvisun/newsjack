package main

import "testing"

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
