package config

import (
	"errors"
	"os"
	"strings"
	"testing"
)

type TestConfig struct {
	BaseConfig `yaml:",inline"`
	Service    struct {
		Key1 string `yaml:"key1" env:"KEY1"`
		Key2 int    `yaml:"key2" env:"KEY2"`
	} `yaml:"service" env-prefix:"SERVICE_" required:"false"`
}

type TestNoEmbedConfig struct {
	Service struct {
		Key1 string `yaml:"key1" env:"KEY1"`
	} `yaml:"service" env-prefix:"SERVICE_" required:"false"`
}

func TestConfigLayering(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	baseContent := []byte(`
port: 8080
environment:
  name: local
api:
  baseUrl: "http://base"
`)
	os.WriteFile(".env.local.base.yaml", baseContent, 0644)

	serviceContent := []byte(`
api:
  baseUrl: "http://service"
service:
  key1: "file1"
`)
	os.WriteFile(".env.local.yaml", serviceContent, 0644)

	os.Setenv("API_BASE_URL", "http://env")
	os.Setenv("SERVICE_KEY2", "42")
	defer os.Unsetenv("API_BASE_URL")
	defer os.Unsetenv("SERVICE_KEY2")

	cfg, err := GetConfig[TestConfig]("local")
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
	if cfg.Environment.Name != "local" {
		t.Errorf("Environment.Name = %s, want local", cfg.Environment.Name)
	}
	if cfg.API.BaseURL != "http://env" {
		t.Errorf("API.BaseURL = %s, want http://env", cfg.API.BaseURL)
	}
	if cfg.Service.Key1 != "file1" {
		t.Errorf("Service.Key1 = %s, want file1", cfg.Service.Key1)
	}
	if cfg.Service.Key2 != 42 {
		t.Errorf("Service.Key2 = %d, want 42", cfg.Service.Key2)
	}
}

func TestNoFiles(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.Setenv("ENVIRONMENT_NAME", "prod")
	defer os.Unsetenv("ENVIRONMENT_NAME")

	cfg, err := GetConfig[TestConfig]("prod")
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
	if cfg.Environment.Name != "prod" {
		t.Errorf("expected prod, got %s", cfg.Environment.Name)
	}
	if cfg.Port != 8888 {
		t.Errorf("expected default 8888, got %d", cfg.Port)
	}
}

func TestEmptyServiceFile(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.WriteFile(".env.dev.base.yaml", []byte(`environment: { name: dev }`), 0644)
	os.WriteFile(".env.dev.yaml", []byte(``), 0644)

	cfg, err := GetConfig[TestConfig]("dev")
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
	if cfg.Environment.Name != "dev" {
		t.Errorf("expected dev")
	}
}

func TestMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.WriteFile(".env.bad.base.yaml", []byte(`unclosed: "string`), 0644)
	_, err := GetConfig[TestConfig]("bad")
	if err == nil {
		t.Fatalf("expected error")
	}
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected ParseError, got %T: %v", err, err)
	}
	if !strings.Contains(pe.Source, ".env.bad.base.yaml") {
		t.Errorf("wrong source: %s", pe.Source)
	}
}

func TestNoEmbed(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.WriteFile(".env.test.base.yaml", []byte(`environment: { name: test }`), 0644)
	
	_, err := GetConfig[TestNoEmbedConfig]("test")
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
}
