package conf

import (
	"os"
	"testing"
)

func TestConfigLayering(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.WriteFile(".env.local.yaml", []byte(`
session:
  duration: 48
`), 0644)
	os.Setenv("ENVIRONMENT_NAME", "local")
	defer os.Unsetenv("ENVIRONMENT_NAME")
	os.Setenv("SESSION_DURATION", "96")
	defer os.Unsetenv("SESSION_DURATION")

	// Call Init to test it (but config loading happens in GetConfig)
	// Actually we should test that Conf resolves correctly
	Config = nil
	// we skip paseto keys check if they are empty so we set dummy
	os.Setenv("SESSIONS_PRIVATE_KEY", "7a25f200903936c78327e1777f792cc77abd4882613f8f085c84bf77eb2ec48164937b54fcb0957165d6f7bc914ae3e0fa8c180f5b97d15f43dc9f644421c1d7")
	os.Setenv("SESSIONS_PUBLIC_KEY", "64937b54fcb0957165d6f7bc914ae3e0fa8c180f5b97d15f43dc9f644421c1d7")
	defer os.Unsetenv("SESSIONS_PRIVATE_KEY")
	defer os.Unsetenv("SESSIONS_PUBLIC_KEY")

	Init()
	if Config.Session.Duration != 96 {
		t.Errorf("expected 96, got %d", Config.Session.Duration)
	}
}
