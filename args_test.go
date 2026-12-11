package main

import (
	"flag"
	"testing"
)

func TestRegisterFlags(t *testing.T) {
	flags := flag.NewFlagSet("avahi-aliases", flag.ContinueOnError)

	var opts Args
	registerFlags(flags, &opts)

	for _, name := range []string{"config", "c", "help", "h"} {
		t.Run(name, func(t *testing.T) {
			if flags.Lookup(name) == nil {
				t.Errorf("flag %q is not registered", name)
			}
		})
	}

	want := Args{
		ConfigPath: "aliases.conf",
	}

	if opts != want {
		t.Errorf("default arguments = %+v, want %+v", opts, want)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Args
		wantErr bool
	}{
		{
			name: "default configuration path",
			want: Args{ConfigPath: "aliases.conf"},
		},
		{
			name: "absolute configuration path",
			args: []string{"--config", "/etc/avahi-aliases/aliases.conf"},
			want: Args{ConfigPath: "/etc/avahi-aliases/aliases.conf"},
		},
		{
			name: "relative configuration path",
			args: []string{"--config", "fixtures/aliases.conf"},
			want: Args{ConfigPath: "fixtures/aliases.conf"},
		},
		{
			name: "configuration shorthand",
			args: []string{"-c", "fixtures/aliases.conf"},
			want: Args{ConfigPath: "fixtures/aliases.conf"},
		},
		{
			name:    "missing configuration path",
			args:    []string{"--config"},
			wantErr: true,
		},
		{
			name:    "empty configuration path",
			args:    []string{"--config", ""},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"--unknown"},
			wantErr: true,
		},
		{
			name:    "unexpected positional argument",
			args:    []string{"aliases.conf"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if got != tt.want {
				t.Errorf("parseArgs() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
