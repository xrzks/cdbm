package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestInstallShellIntegration(t *testing.T) {
	tests := []struct {
		shell     string
		expectErr bool
	}{
		{"zsh", false},
		{"bash", false},
		{"fish", false},
		{"", true},
		{"unsupported", true},
	}

	for _, tt := range tests {
		t.Run(tt.shell, func(t *testing.T) {
			var out bytes.Buffer
			err := installShellIntegration(&out, tt.shell)
			strOutput := out.String()

			if (err != nil) != tt.expectErr {
				t.Errorf("Expected error: %v, got error: %v", tt.expectErr, err)
			}

			if !tt.expectErr {
				if len(strOutput) == 0 {
					t.Error("Expected output for supported shell, but got empty string")
				}
			} else {
				if tt.shell == "" {
					if !strings.Contains(err.Error(), "no shell specified") {
						t.Errorf("Expected 'no shell specified' error message, got: %v", err)
					}
				} else {
					if !strings.Contains(err.Error(), "unsupported shell") {
						t.Errorf("Expected 'unsupported shell' error message, got: %v", err)
					}
				}
			}
		})
	}
}
