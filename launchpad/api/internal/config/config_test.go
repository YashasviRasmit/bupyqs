package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != ModeKubernetes || c.Addr != ":8080" || c.BaseDomain != "localtest.me" || c.DefaultTTL != 4*time.Hour ||
		c.MaxTTL != 72*time.Hour || c.MaxPreviews != 10 || !c.GitHubEnabled || c.JanitorInterval != 0 || c.PublicPort != 80 {
		t.Errorf("defaults = %+v", c)
	}
}

func TestDemoModeRunsTheJanitorInProcess(t *testing.T) {
	c, err := Load(env(map[string]string{"LAUNCHPAD_MODE": "demo"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.JanitorInterval != 30*time.Second {
		t.Errorf("demo janitor interval = %v", c.JanitorInterval)
	}
}

func TestInvalidValuesAreAllReported(t *testing.T) {
	_, err := Load(env(map[string]string{
		"LAUNCHPAD_MODE":              "cloud",
		"LAUNCHPAD_MAX_PREVIEWS":      "ten",
		"LAUNCHPAD_DEFAULT_TTL_HOURS": "100",
		"LAUNCHPAD_JANITOR_INTERVAL":  "soon",
		"LAUNCHPAD_GITHUB_ENABLED":    "maybe",
		"LAUNCHPAD_URL_SCHEME":        "ftp",
	}))
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"LAUNCHPAD_MODE", "LAUNCHPAD_MAX_PREVIEWS", "LAUNCHPAD_DEFAULT_TTL_HOURS", "LAUNCHPAD_JANITOR_INTERVAL", "LAUNCHPAD_GITHUB_ENABLED", "LAUNCHPAD_URL_SCHEME"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s:\n%v", want, err)
		}
	}
}
