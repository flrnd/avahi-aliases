package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

type Args struct {
	ConfigPath string
	Help       bool
}

// printUsage displays the supported command-line options.
func printUsage() {
	fmt.Println("Usage: avahi-aliases [options]")
	fmt.Println("\nOptions:")
	fmt.Println("  -c, --config PATH    Path to configuration file (default: aliases.conf)")
	fmt.Println("  -h, --help           Display help and exit")
}

// registerFlags declares the supported command-line flags and their defaults.
func registerFlags(flags *flag.FlagSet, opts *Args) {
	opts.ConfigPath = "aliases.conf"

	setConfigPath := func(value string) error {
		if value == "" {
			return errors.New("configuration file path cannot be empty")
		}

		opts.ConfigPath = value
		return nil
	}

	flags.Func("config", "Path to the configuration file", setConfigPath)
	flags.Func("c", "Shorthand for --config", setConfigPath)
	flags.BoolVar(&opts.Help, "help", false, "Display help and exit")
	flags.BoolVar(&opts.Help, "h", false, "Shorthand for --help")
}

// parseArgs parses and validates command-line arguments.
func parseArgs(args []string) (Args, error) {
	flags := flag.NewFlagSet("avahi-aliases", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var opts Args
	registerFlags(flags, &opts)

	if err := flags.Parse(args); err != nil {
		return Args{}, err
	}

	if flags.NArg() > 0 {
		return Args{}, fmt.Errorf("unexpected positional arguments: %q", flags.Args())
	}

	return opts, nil
}
