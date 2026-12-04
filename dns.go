package main

import (
	"fmt"
	"strings"
)

// encodeDNSName encodes a domain name into DNS wire format.
// Each label is prefixed with its length, and the name is terminated
// with a zero-length root label.
//
// The caller must provide a valid domain name.
func encodeDNSName(name string) []byte {
	name = strings.TrimSuffix(name, ".")

	result := make([]byte, 0, len(name)+2)

	for label := range strings.SplitSeq(name, ".") {
		result = append(result, byte(len(label)))
		result = append(result, label...)
	}

	return append(result, 0)
}

// validateDNSLabel validates a DNS label using hostname restrictions
// (RFC 1034 and RFC 1123).
//
// DNS labels allow a broader range of characters but we enforce
// ASCII letters, digits and hyphens because aliases are intended to
// be used as application hostnames.
func validateDNSLabel(label string) error {
	if len(label) == 0 || len(label) > 63 {
		return fmt.Errorf("DNS label must contain between 1 and 63 bytes")
	}

	if label[0] == '-' || label[len(label)-1] == '-' {
		return fmt.Errorf("DNS label must not start or end with a hyphen")
	}

	for _, c := range label {
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '-':
		default:
			return fmt.Errorf("invalid character %q in DNS label", c)
		}
	}

	return nil
}
