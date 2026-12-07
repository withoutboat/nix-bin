package main

import "testing"

func TestResolveConfigFilePrecedence(t *testing.T) {
	t.Setenv("PROJECTS_FILE", "from-env.yml")
	t.Setenv("PROJECTS_CONFIG", "secondary.yml")
	t.Setenv("PROJECTOR_CONFIG", "tertiary.yml")

	if got := resolveConfigFile("from-flag.yml", []string{"from-arg.yml"}); got != "from-flag.yml" {
		t.Fatalf("flag precedence: got %q", got)
	}
	if got := resolveConfigFile("", []string{"from-arg.yml"}); got != "from-arg.yml" {
		t.Fatalf("argument precedence: got %q", got)
	}
	if got := resolveConfigFile("", nil); got != "from-env.yml" {
		t.Fatalf("environment precedence: got %q", got)
	}
}
