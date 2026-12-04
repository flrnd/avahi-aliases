package main

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseAliases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr string
	}{
		{
			name:  "valid aliases",
			input: "web\nmail\nstorage",
			want:  []string{"web", "mail", "storage"},
		},
		{
			name:  "empty configuration",
			input: "",
		},
		{
			name:  "blank lines",
			input: "\nweb\n\nmail\n",
			want:  []string{"web", "mail"},
		},
		{
			name:  "comments",
			input: "# Application aliases\nweb\n# Storage aliases\nstorage",
			want:  []string{"web", "storage"},
		},
		{
			name:  "inline comments",
			input: "web # Web server\nmail # Mail server",
			want:  []string{"web", "mail"},
		},
		{
			name:  "whitespace",
			input: "  web  \n\tmail\t\n   \n",
			want:  []string{"web", "mail"},
		},
		{
			name:  "duplicate aliases",
			input: "web\nmail\nweb\nmail",
			want:  []string{"web", "mail"},
		},
		{
			name:  "case-insensitive duplicates",
			input: "Web\nweb\nWEB\nmail",
			want:  []string{"Web", "mail"},
		},
		{
			name:  "windows line endings",
			input: "web\r\nmail\r\n",
			want:  []string{"web", "mail"},
		},
		{
			name:    "invalid alias",
			input:   "invalid_alias",
			wantErr: `line 1: invalid alias "invalid_alias"`,
		},
		{
			name:    "invalid alias after valid entries",
			input:   "# Aliases\nweb\n\nmail\ninvalid_alias",
			wantErr: `line 5: invalid alias "invalid_alias"`,
		},
		{
			name:    "fully qualified hostname",
			input:   "web.server.local",
			wantErr: `line 1: invalid alias "web.server.local"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAliases(strings.NewReader(tt.input))

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseAliases() error = %v, want %q",
						err, tt.wantErr)
				}

				if got != nil {
					t.Errorf("parseAliases() = %v, want nil", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("parseAliases() unexpected error: %v", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("parseAliases() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseAliasesScannerError(t *testing.T) {
	input := "web\n" + strings.Repeat("a", bufio.MaxScanTokenSize+1)

	got, err := parseAliases(strings.NewReader(input))

	if err == nil {
		t.Fatal("parseAliases() expected scanner error")
	}

	if !strings.Contains(err.Error(), "parse aliases:") {
		t.Errorf("parseAliases() unexpected error: %v", err)
	}

	if got != nil {
		t.Errorf("parseAliases() = %v, want nil", got)
	}
}

func TestLoadAliases(t *testing.T) {
	tests := []struct {
		name    string
		content string
		missing bool
		want    []string
		wantErr string
	}{
		{
			name:    "valid configuration",
			content: "web\nmail\nstorage\n",
			want:    []string{"web", "mail", "storage"},
		},
		{
			name:    "empty configuration",
			content: "",
		},
		{
			name:    "missing configuration",
			missing: true,
			wantErr: "open configuration:",
		},
		{
			name:    "invalid configuration",
			content: "web\ninvalid_alias\n",
			wantErr: `line 2: invalid alias "invalid_alias"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "aliases.conf")

			if !tt.missing {
				if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
					t.Fatalf("create configuration: %v", err)
				}
			}

			got, err := loadAliases(path)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("loadAliases() error = %v, want %q",
						err, tt.wantErr)
				}

				if got != nil {
					t.Errorf("loadAliases() = %v, want nil", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("loadAliases() unexpected error: %v", err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("loadAliases() = %v, want %v", got, tt.want)
			}
		})
	}
}
