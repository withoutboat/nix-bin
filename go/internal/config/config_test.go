package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRepoNameFromURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"https", "https://github.com/owner/repo.git", "repo"},
		{"ssh", "git@github.com:owner/repo.git", "repo"},
		{"ssh url", "ssh://git@github.com/owner/repo.git", "repo"},
		{"trailing slash", "https://github.com/owner/repo/", "repo"},
		{"plain name", "repo", "repo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RepoNameFromURL(tt.url); got != tt.want {
				t.Fatalf("RepoNameFromURL(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestParseConfigMappingAndAliases(t *testing.T) {
	input := `nix:
  repos:
    - https://github.com/withoutboat/nix-core.git
    - name: nix-home
      url: git@github.com:withoutboat/nix-home.git
  aliases:
    core: nix-core
`
	cfg, err := ParseConfig([]byte(input))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	want := []Project{{
		Name: "nix",
		Repos: []RepoEntry{
			{Name: "nix-core", URL: "https://github.com/withoutboat/nix-core.git"},
			{Name: "nix-home", URL: "git@github.com:withoutboat/nix-home.git"},
		},
	}}
	if !reflect.DeepEqual(cfg.Projects, want) {
		t.Fatalf("projects = %#v, want %#v", cfg.Projects, want)
	}
}

func TestParseConfigSequenceFormat(t *testing.T) {
	input := `- personal:
    - https://github.com/withoutboat/dotfiles.git
- work:
    repositories:
      - name: infra
        url: git@github.com:withoutboat/infra.git
`
	cfg, err := ParseConfig([]byte(input))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if len(cfg.Projects) != 2 || cfg.Projects[0].Name != "personal" || cfg.Projects[1].Name != "work" {
		t.Fatalf("unexpected projects: %#v", cfg.Projects)
	}
	if got := cfg.Projects[1].Repos[0]; got.Name != "infra" || got.URL != "git@github.com:withoutboat/infra.git" {
		t.Fatalf("unexpected repository: %#v", got)
	}
}

func TestParseConfigRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"[unclosed", "- project: [", "42"} {
		t.Run(strings.ReplaceAll(input, " ", "_"), func(t *testing.T) {
			if _, err := ParseConfig([]byte(input)); err == nil {
				t.Fatalf("ParseConfig(%q) expected an error", input)
			}
		})
	}
}

func TestLoadConfigAndExpandPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	configPath := filepath.Join(home, "projects.yml")
	if err := os.WriteFile(configPath, []byte("nix:\n  - https://github.com/withoutboat/nix-core.git\n"), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("~/projects.yml")
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if len(cfg.Projects) != 1 || cfg.Projects[0].Name != "nix" {
		t.Fatalf("unexpected config: %#v", cfg)
	}
	if _, err := LoadConfig(filepath.Join(home, "missing.yml")); err == nil {
		t.Fatal("LoadConfig() expected missing-file error")
	}
}

func TestProjectRootsAndRootsFileRoundTrip(t *testing.T) {
	cfg := &Config{Projects: []Project{{Name: "nix"}, {Name: "work"}}}
	home := t.TempDir()
	want := []string{filepath.Join(home, "nix"), filepath.Join(home, "work")}
	if got := cfg.ProjectRoots(home); !reflect.DeepEqual(got, want) {
		t.Fatalf("ProjectRoots() = %#v, want %#v", got, want)
	}
	if err := SaveRootsFile(home, want); err != nil {
		t.Fatalf("SaveRootsFile() error = %v", err)
	}
	got, err := ReadRootsFile(home)
	if err != nil {
		t.Fatalf("ReadRootsFile() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadRootsFile() = %#v, want %#v", got, want)
	}
}
