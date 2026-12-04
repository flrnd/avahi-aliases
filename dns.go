package main

import "strings"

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
