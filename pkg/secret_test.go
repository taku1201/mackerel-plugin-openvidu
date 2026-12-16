package mpopenvidu

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeSecret(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadSecretFile(t *testing.T) {
	for _, ending := range []string{"", "\n", "\r\n"} {
		got, err := readSecretFile(writeSecret(t, " test-only "+ending))
		if err != nil || got != " test-only " {
			t.Errorf("unexpected result for ending %q", ending)
		}
	}
	for _, value := range []string{"", " \t\n", "\n", "test-only\n\n", "test-only\nsecond", "test-only\r", "test-only\x00"} {
		if _, err := readSecretFile(writeSecret(t, value)); err == nil {
			t.Error("accepted invalid file")
		}
	}
}

func TestSecretFlags(t *testing.T) {
	path := writeSecret(t, "test-only")
	for _, tt := range []struct {
		name  string
		args  []string
		valid bool
	}{
		{"legacy", []string{"-secret", "test-only"}, true},
		{"missing", nil, false},
		{"empty direct", []string{"-secret="}, false},
		{"both", []string{"-secret", "test-only", "-secret-file", path}, false},
		{"both with empty flag", []string{"-secret=", "-secret-file", path}, false},
		{"empty path", []string{"-secret-file="}, false},
		{"missing file", []string{"-secret-file", path + ".missing"}, false},
		{"directory", []string{"-secret-file", t.TempDir()}, false},
		{"invalid content", []string{"-secret-file", writeSecret(t, "test-only\nsecond")}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := pluginCommand("https://example.invalid/openvidu/api", tt.args...)
			cmd.Env = append(os.Environ(), "MACKEREL_AGENT_PLUGIN_META=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if (err == nil) != tt.valid {
				t.Fatalf("unexpected exit status: %v", err)
			}
			if !tt.valid && (stdout.Len() != 0 || stderr.Len() == 0) {
				t.Error("expected only an error on stderr")
			}
			if bytes.Contains(stdout.Bytes(), []byte("test-only")) || bytes.Contains(stderr.Bytes(), []byte("test-only")) {
				t.Error("output contains secret")
			}
		})
	}
}
