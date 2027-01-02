package config

import "regexp"

// pathElement is one folder or file name: no separator, no drive or stream
// mark, no NUL, and something besides dots, so "." and ".." never match.
var pathElement = regexp.MustCompile(`^[^/\\:\x00]*[^/\\:.\x00][^/\\:\x00]*$`)

// IsPathElement reports whether value names one entry inside a folder. Every
// identifier that becomes part of a path goes through it.
func IsPathElement(value string) bool {
	return pathElement.MatchString(value)
}
