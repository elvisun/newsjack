package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseFeedPreservesRSSPubDate(t *testing.T) {
	xmlText := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
<title>Fixture RSS</title>
<link>https://example.com/feed</link>
<item>
  <title>Dated story</title>
  <link>https://example.com/dated</link>
  <guid>https://example.com/dated</guid>
  <description>Story with an RSS pubDate.</description>
  <pubDate>Wed, 16 Sep 2026 13:13:25 +0000</pubDate>
</item>
<item>
  <title>Undated story</title>
  <link>https://example.com/undated</link>
  <guid>https://example.com/undated</guid>
  <description>Story without any feed date.</description>
</item>
</channel></rss>`
	items, err := parseFeed(xmlText, "https://example.com/feed", 10)
	if err != nil {
		t.Fatalf("parseFeed error=%v", err)
	}
	if len(items) != 2 {
		t.Fatalf("items=%d, want 2", len(items))
	}
	if got := items[0]["published_at"]; got != "2026-09-16T13:13:25Z" {
		t.Fatalf("RSS pubDate published_at=%#v, want 2026-09-16T13:13:25Z", got)
	}
	if got := items[1]["published_at"]; got != nil {
		t.Fatalf("missing pubDate published_at=%#v, want nil", got)
	}
}

func TestParseFeedPreservesRSSDateVariants(t *testing.T) {
	cases := []struct {
		name string
		date string
		want string
	}{
		{"no weekday four-digit year numeric offset", "16 Sep 2026 13:13:25 +0000", "2026-09-16T13:13:25Z"},
		{"weekday two-digit year numeric offset", "Wed, 16 Sep 26 13:13:25 +0000", "2026-09-16T13:13:25Z"},
		{"no weekday two-digit year numeric offset", "16 Sep 26 13:13:25 +0000", "2026-09-16T13:13:25Z"},
		{"rfc822 without seconds", "16 Sep 26 13:13 +0000", "2026-09-16T13:13:00Z"},
		{"named zone EST", "Wed, 16 Sep 2026 13:13:25 EST", "2026-09-16T18:13:25Z"},
		{"named zone PDT", "16 Sep 2026 13:13:25 PDT", "2026-09-16T20:13:25Z"},
		{"named zone GMT without weekday", "16 Sep 2026 13:13:25 GMT", "2026-09-16T13:13:25Z"},
		{"named zone GMT two-digit year", "Wed, 16 Sep 26 13:13:25 GMT", "2026-09-16T13:13:25Z"},
		{"negative numeric offset preserved", "Wed, 16 Sep 2026 13:13:25 -0700", "2026-09-16T20:13:25Z"},
		{"positive numeric offset preserved", "16 Sep 2026 13:13:25 +0530", "2026-09-16T07:43:25Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			xmlText := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Fixture RSS</title>
<item><title>Story %s</title><link>https://example.com/story</link><description>Story description.</description><pubDate>%s</pubDate></item>
</channel></rss>`, tc.name, tc.date)
			items, err := parseFeed(xmlText, "https://example.com/feed", 10)
			if err != nil {
				t.Fatalf("parseFeed error=%v", err)
			}
			if len(items) != 1 {
				t.Fatalf("items=%d, want 1", len(items))
			}
			if got := items[0]["published_at"]; got != tc.want {
				t.Fatalf("pubDate %q published_at=%#v, want %s", tc.date, got, tc.want)
			}
		})
	}
}

func TestParseFeedPreservesAtomDates(t *testing.T) {
	xmlText := `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
<title>Fixture Atom</title>
<entry>
  <title>Published story</title>
  <link href="https://example.com/published"/>
  <id>https://example.com/published</id>
  <published>2026-09-17T08:30:00Z</published>
  <updated>2026-09-18T09:45:00Z</updated>
  <summary>Atom entry with published and updated timestamps.</summary>
</entry>
<entry>
  <title>Updated-only story</title>
  <link href="https://example.com/updated"/>
  <id>https://example.com/updated</id>
  <updated>2026-09-18T09:45:00Z</updated>
  <summary>Atom entry with only an updated timestamp.</summary>
</entry>
</feed>`
	items, err := parseFeed(xmlText, "https://example.com/atom", 10)
	if err != nil {
		t.Fatalf("parseFeed error=%v", err)
	}
	if len(items) != 2 {
		t.Fatalf("items=%d, want 2", len(items))
	}
	if got := items[0]["published_at"]; got != "2026-09-17T08:30:00Z" {
		t.Fatalf("Atom published published_at=%#v, want 2026-09-17T08:30:00Z", got)
	}
	if got := items[1]["published_at"]; got != "2026-09-18T09:45:00Z" {
		t.Fatalf("Atom updated published_at=%#v, want 2026-09-18T09:45:00Z", got)
	}
}

func TestFeedPubDateDrivesAgeFilterAndDecay(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	fresh := now.Add(-2 * time.Hour).Format(time.RFC1123Z)
	old := now.Add(-48 * time.Hour).Format(time.RFC1123Z)
	xmlText := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Fixture Feed</title>
<item><title>Fresh story</title><link>https://example.com/fresh</link><description>Recent coverage.</description><pubDate>%s</pubDate></item>
<item><title>Old story</title><link>https://example.com/old</link><description>Stale coverage.</description><pubDate>%s</pubDate></item>
</channel></rss>`, fresh, old)
	raw, err := parseFeed(xmlText, "https://example.com/feed", 10)
	if err != nil {
		t.Fatalf("parseFeed error=%v", err)
	}
	var items []evidenceItem
	for _, item := range raw {
		items = append(items, evidenceFromMap(item))
	}
	filtered := filterItemsByAge(items, now, 24)
	if len(filtered) != 1 || filtered[0].Title != "Fresh story" {
		t.Fatalf("filtered items=%#v, want only Fresh story", filtered)
	}
	scored := scoreSignal(signalCluster{Evidence: filtered}, defaultProfile(), map[string]map[string]any{}, now, detectorOptions{LookbackDays: 1})
	if got := valueOrEmptyMap(scored["features"])["decay_bucket"]; got != "4hr" {
		t.Fatalf("decay_bucket=%v, want 4hr (features=%#v)", got, scored["features"])
	}
	evidence := mapSlice(scored["evidence"])
	if len(evidence) != 1 || evidence[0]["published_at"] != now.Add(-2*time.Hour).Format(time.RFC3339Nano) {
		t.Fatalf("evidence published_at not preserved: %#v", evidence)
	}
	if kept := filterItemsByAge(items, now, 0); len(kept) != 2 {
		t.Fatalf("max-age-hours=0 should disable age filtering, kept=%d", len(kept))
	}
}

func TestDetectorRunFeedPubDateAgeFilterWithoutNetwork(t *testing.T) {
	repo := repoRootForTest(t)
	dir := t.TempDir()
	now := time.Now().UTC()
	fresh := now.Add(-2 * time.Hour).Format(time.RFC1123Z)
	old := now.Add(-48 * time.Hour).Format(time.RFC1123Z)
	feedPath := filepath.Join(dir, "feed.xml")
	feed := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Fixture Feed</title>
<item><title>Fresh major story about regulators and AI agents</title><link>https://example.com/fresh-story</link><description>Regulators open an inquiry into AI agent deployments.</description><guid>https://example.com/fresh-story</guid><pubDate>%s</pubDate></item>
<item><title>Old major story about a merger review</title><link>https://example.com/old-story</link><description>Officials review a large acquisition.</description><guid>https://example.com/old-story</guid><pubDate>%s</pubDate></item>
</channel></rss>`, fresh, old)
	if err := os.WriteFile(feedPath, []byte(feed), 0o644); err != nil {
		t.Fatal(err)
	}
	withTempEnv(t, map[string]string{
		"HOME":                    t.TempDir(),
		"NEWSJACK_HOME":           "",
		"NEWSJACK_ROOT":           repo,
		"NEWSJACK_NO_AUTO_UPDATE": "1",
		"NEWSJACK_IGNORE_DOTENV":  "1",
	}, func() {
		runFeed := func(maxAge string) map[string]any {
			var out, errBuf bytes.Buffer
			code := runCLI([]string{"detector", "run", "--feed-url", feedPath, "--feed-only", "--limit", "5", "--min-queue-priority", "0", "--min-major-news", "0", "--max-age-hours", maxAge}, &out, &errBuf)
			if code != 0 {
				t.Fatalf("detector run --max-age-hours %s code=%d stderr=%s", maxAge, code, errBuf.String())
			}
			var payload map[string]any
			if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
				t.Fatalf("invalid detector JSON: %v", err)
			}
			return payload
		}

		limited := runFeed("24")
		signals := signalSlice(limited["signals"])
		if len(signals) != 1 {
			t.Fatalf("max-age-hours 24 signals=%d, want 1 (fresh only); payload=%#v", len(signals), limited["signals"])
		}
		evidence := mapSlice(signals[0]["evidence"])
		if len(evidence) == 0 || stringValue(evidence[0]["published_at"]) == "" {
			t.Fatalf("fresh evidence missing published_at: %#v", evidence)
		}
		if got := valueOrEmptyMap(signals[0]["features"])["decay_bucket"]; got == "unknown" || got == "" {
			t.Fatalf("fresh signal decay_bucket=%v, want known bucket", got)
		}

		unlimited := runFeed("0")
		if got := len(signalSlice(unlimited["signals"])); got != 2 {
			t.Fatalf("max-age-hours 0 signals=%d, want 2 (age filtering disabled)", got)
		}
	})
}
