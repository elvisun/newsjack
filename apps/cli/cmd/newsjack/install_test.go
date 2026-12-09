package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallGeneratesInstructionOnlySkills(t *testing.T) {
	repo := repoRootForTest(t)
	home := t.TempDir()
	codexSkills := filepath.Join(home, ".agents", "skills")
	withTempEnv(t, map[string]string{
		"HOME":                         home,
		"NEWSJACK_CODEX_SKILLS_DIR":    codexSkills,
		"NEWSJACK_CLAUDE_SKILLS_DIR":   filepath.Join(home, ".claude", "skills"),
		"NEWSJACK_OPENCLAW_SKILLS_DIR": filepath.Join(home, ".openclaw", "skills"),
		"NEWSJACK_HERMES_SKILLS_DIR":   filepath.Join(home, ".hermes", "skills"),
	}, func() {
		opts := installOptions{Source: repo, Runtimes: "codex", CLI: commandInvocation{Command: filepath.Join(home, ".newsjack", "bin", "newsjack")}, Repo: defaultRepo, Ref: defaultRef}
		var out, err bytes.Buffer
		if installErr := installRuntimeSkills(opts, &out, &err); installErr != nil {
			t.Fatalf("install failed: %v stderr=%s", installErr, err.String())
		}
		skillDir := filepath.Join(codexSkills, "newsjack-detector")
		if !fileExists(filepath.Join(skillDir, "SKILL.md")) {
			t.Fatalf("SKILL.md not installed")
		}
		if dirExists(filepath.Join(skillDir, "scripts")) {
			t.Fatalf("scripts directory copied into runtime skill dir")
		}
		if !fileExists(filepath.Join(skillDir, ".newsjack-installed")) {
			t.Fatalf("marker missing")
		}
		const captureGuide = "AI-ANSWER-CAPTURE.md"
		want, readErr := os.ReadFile(filepath.Join(repo, "skills", captureGuide))
		if readErr != nil {
			t.Fatal(readErr)
		}
		got, readErr := os.ReadFile(filepath.Join(codexSkills, captureGuide))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("installed %s differs from the source", captureGuide)
		}
		// skill-local scripts must ship with the skill (only folders named "scripts" are skipped)
		for _, rel := range []string{
			filepath.Join("coverage-reel", "render.mjs"),
			filepath.Join("coverage-reel", "timeline.mjs"),
			filepath.Join("coverage-reel", "reel-player.js"),
			filepath.Join("coverage-reel", "mp4mux.mjs"),
			filepath.Join("press-clip", "clip.mjs"),
		} {
			if !fileExists(filepath.Join(codexSkills, rel)) {
				t.Fatalf("%s not installed", rel)
			}
		}
	})
}
