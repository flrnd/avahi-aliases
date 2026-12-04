package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// parseAliases reads aliases from a reader, ignoring comments,
// empty lines and duplicate entries.
func parseAliases(r io.Reader) ([]string, error) {
	var aliases []string

	seen := make(map[string]struct{})
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		alias := strings.TrimSpace(line)

		if alias == "" {
			continue
		}

		if _, exists := seen[alias]; exists {
			continue
		}

		seen[alias] = struct{}{}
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
