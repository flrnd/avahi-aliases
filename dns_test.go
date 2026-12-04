package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeDNSName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{
			name:  "single label",
			input: "local",
			want:  []byte("\x05local\x00"),
		},
		{
			name:  "multiple labels",
			input: "atlas.local",
			want:  []byte("\x05atlas\x05local\x00"),
		},
		{
			name:  "trailing dot",
			input: "atlas.local.",
			want:  []byte("\x05atlas\x05local\x00"),
		},
		{
			name:  "nested hostname",
			input: "web.atlas.local",
			want:  []byte("\x03web\x05atlas\x05local\x00"),
		},
		{
			name:  "mixed case",
			input: "Atlas.local",
			want:  []byte("\x05Atlas\x05local\x00"),
		},
		{
			name:  "maximum label length",
			input: strings.Repeat("a", 63),
			want:  []byte("\x3f" + strings.Repeat("a", 63) + "\x00"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := encodeDNSName(tt.input)

			if !bytes.Equal(got, tt.want) {
				t.Errorf(
					"encodeDNSName(%q) = %x, want %x",
					tt.input, got, tt.want,
				)
			}
		})
	}
}

func TestValidateDNSLabel(t *testing.T) {
	tests := []struct {
		name    string
		label   string
		wantErr bool
	}{
		{"valid label", "web", false},
		{"single character", "a", false},
		{"uppercase", "WEB", false},
		{"mixed case", "WebServer", false},
		{"numeric", "123", false},
		{"alphanumeric", "storage01", false},
		{"internal hyphen", "web-server", false},
		{"maximum length", strings.Repeat("a", 63), false},
		{"empty label", "", true},
		{"excessive length", strings.Repeat("a", 64), true},
		{"leading hyphen", "-web", true},
		{"trailing hyphen", "web-", true},
		{"underscore", "web_server", true},
		{"multiple labels", "web.local", true},
		{"whitespace", "web server", true},
		{"non-ASCII", "café", true},
		{"special character", "web!", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDNSLabel(tt.label)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"validateDNSLabel(%q) = %v, wantErr %v",
					tt.label, err, tt.wantErr,
				)
			}
		})
	}
}
