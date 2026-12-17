package config

import (
	"os"
	"testing"
)

func TestInitConfiguration(t *testing.T) {
	// Happy path
	config, err := InitConfiguration("../config-example.toml")
	if err != nil {
		t.Fatal(err)
	}
	if config == nil {
		t.Fatal("expected config, got nil")
	}

	// File does not exist
	_, err = InitConfiguration("does_not_exist.toml")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	// Invalid YAML
	_, err = InitConfiguration("invalid.toml")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestInitConfigurationAppDefaults(t *testing.T) {
	configFile := t.TempDir() + "/config.toml"
	content := "[database]\nurl = \"postgres://localhost/test\"\nmaxopenconns = 1\nconnmaxlifetime = 1\n\n[server]\nsessionkey = \"key\"\n"
	if err := os.WriteFile(configFile, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	config, err := InitConfiguration(configFile)
	if err != nil {
		t.Fatal(err)
	}

	if got := config.GetString(AppName); got != "Geek Swimmers" {
		t.Errorf("expected default app name, got %q", got)
	}
	if got := config.GetString(AppLogo); got != "logo.png" {
		t.Errorf("expected default app logo, got %q", got)
	}
}
