package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// parseAliases reads and validates aliases from a reader, ignoring comments,
// empty lines and duplicate entries.
func parseAliases(r io.Reader) ([]string, error) {
	var aliases []string

	seen := make(map[string]struct{})
	scanner := bufio.NewScanner(r)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++

		line, _, _ := strings.Cut(scanner.Text(), "#")
		alias := strings.TrimSpace(line)

		if alias == "" {
			continue
		}

		if err := validateDNSLabel(alias); err != nil {
			return nil, fmt.Errorf("line %d: invalid alias %q: %w",
				lineNumber, alias, err)
		}

		key := strings.ToLower(alias)

		if _, exists := seen[key]; exists {
			continue
		}

		seen[key] = struct{}{}
		aliases = append(aliases, alias)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("parse aliases: %w", err)
	}

	return aliases, nil
}

// loadAliases loads aliases from the specified configuration file.
func loadAliases(path string) (aliases []string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open configuration: %w", err)
	}

	defer func() {
		err = errors.Join(err, file.Close())
	}()

	return parseAliases(file)
}
