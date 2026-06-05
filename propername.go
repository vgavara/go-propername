// Package propername provides sanitization and proper casing of human names
// written in Latin script.
package propername

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// boundaryRe matches one or more word boundary characters:
// whitespace, hyphens, and apostrophe variants (U+0027, U+2019, U+02BC).
var boundaryRe = regexp.MustCompile(`[\s\-'\x{2019}\x{02BC}]+`)

// particles is the set of lowercase particles that remain lowercase unless
// they appear as the first word of the string.
var particles = map[string]struct{}{
	// Dutch
	"van": {}, "de": {}, "den": {}, "der": {}, "ten": {}, "ter": {},
	// German
	"von": {}, "zu": {},
	// French / Italian / Spanish / Portuguese
	"di": {}, "da": {}, "del": {}, "della": {}, "degli": {}, "dei": {},
	"las": {}, "los": {}, "le": {}, "la": {}, "dos": {}, "das": {}, "e": {},
	// French / Italian elisions (l', d' — split before apostrophe)
	"l": {}, "d": {},
	// Welsh
	"ap": {}, "ab": {}, "ferch": {}, "verch": {},
	// Arabic (romanized)
	"al": {}, "el": {}, "bin": {}, "bint": {}, "ibn": {}, "abu": {},
	// Scottish
	"of": {},
}

// isParticle reports whether word (lowercased) is a known particle.
func isParticle(lower string) bool {
	_, ok := particles[lower]
	return ok
}

// applyPrefixRule applies Mc/Mac capitalization to a lowercased word.
// Returns the properly cased word and true if a rule matched, otherwise "".false.
func applyPrefixRule(lower string) (string, bool) {
	if len(lower) > 3 && strings.HasPrefix(lower, "mac") {
		rest := lower[3:]
		r, size := utf8.DecodeRuneInString(rest)
		return "Mac" + string(unicode.ToUpper(r)) + rest[size:], true
	}
	if len(lower) > 2 && strings.HasPrefix(lower, "mc") {
		rest := lower[2:]
		r, size := utf8.DecodeRuneInString(rest)
		return "Mc" + string(unicode.ToUpper(r)) + rest[size:], true
	}
	return "", false
}

// capitalizeWord uppercases the first rune of word and lowercases the rest.
func capitalizeWord(word string) string {
	if word == "" {
		return word
	}
	r, size := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(r)) + strings.ToLower(word[size:])
}

// processWord applies casing rules to a single word token.
func processWord(word string, isFirst bool) string {
	if word == "" {
		return word
	}
	lower := strings.ToLower(word)

	if !isFirst && isParticle(lower) {
		return lower
	}

	if prefixed, ok := applyPrefixRule(lower); ok {
		return prefixed
	}

	return capitalizeWord(word)
}

// internalSpaceRe matches runs of whitespace characters.
var internalSpaceRe = regexp.MustCompile(`\s+`)

// Trim removes leading and trailing whitespace from name and collapses
// internal runs of whitespace to a single space.
//
// Example:
//
//	propername.Trim("  john  smith  ") // → "john smith"
func Trim(name string) string {
	s := strings.TrimSpace(name)
	return internalSpaceRe.ReplaceAllString(s, " ")
}

// ToNameCase converts a human name string written in Latin script to proper
// name casing. Whitespace structure is preserved as-is — call [Trim] first
// if you want whitespace sanitized.
//
// Example:
//
//	propername.ToNameCase("john smith")                                     // → "John Smith"
//	propername.ToNameCase("LUDWIG VAN BEETHOVEN")                           // → "Ludwig van Beethoven"
//	propername.ToNameCase("mcdonald")                                       // → "McDonald"
//	propername.ToNameCase("o'brien")                                        // → "O'Brien"
//	propername.ToNameCase(propername.Trim("  john  smith  "))               // → "John Smith"
//	propername.ToNameCase("marie-anne van der berg")                        // → "Marie-Anne van der Berg"
func ToNameCase(name string) string {
	if name == "" {
		return name
	}

	// Split on boundaries, keeping delimiters via FindAllStringIndex
	indices := boundaryRe.FindAllStringIndex(name, -1)

	var sb strings.Builder
	isFirstWord := true
	pos := 0

	for _, loc := range indices {
		start, end := loc[0], loc[1]

		// Word segment before this delimiter
		if start > pos {
			sb.WriteString(processWord(name[pos:start], isFirstWord))
			isFirstWord = false
		}

		// Delimiter — keep as-is
		sb.WriteString(name[start:end])
		pos = end
	}

	// Trailing word segment after last delimiter
	if pos < len(name) {
		sb.WriteString(processWord(name[pos:], isFirstWord))
	}

	return sb.String()
}
