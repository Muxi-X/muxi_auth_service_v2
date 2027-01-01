package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestInitConfigFallsBackWhenNacosDSNIncomplete(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	// Missing group was rejected by SDK v1. Preserve that selection rule in
	// SDK v2 rather than reading a config from its default group.
	t.Setenv("NACOS_AUTH_PASS", "127.0.0.1:1?dataId=auth-test")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("source: local-test-config\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := (&Config{Name: path}).initConfig(); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString("source"); got != "local-test-config" {
		t.Fatalf("local fallback did not load: %q", got)
	}
}
