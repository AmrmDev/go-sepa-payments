// Package domain holds the pure business rules of the SEPA Instant
// payments backend: no AWS, HTTP or database imports here, so the rules
// can be tested and explained on their own.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ibanLengths is the expected total length per country, for the SEPA
// countries this project is most likely to see. A country not listed
// here is not rejected: it falls back to the generic 15–34 length
// check plus mod-97, so a valid IBAN from a country we did not list
// still passes.
var ibanLengths = map[string]int{
	"AD": 24, "AT": 20, "BE": 16, "BG": 22, "CH": 21, "CY": 28,
	"CZ": 24, "DE": 22, "DK": 18, "EE": 20, "ES": 24, "FI": 18,
	"FR": 27, "GB": 22, "GI": 23, "GR": 27, "HR": 21, "HU": 28,
	"IE": 22, "IS": 26, "IT": 27, "LI": 21, "LT": 20, "LU": 20,
	"LV": 21, "MC": 27, "MT": 31, "NL": 18, "NO": 15, "PL": 28,
	"PT": 25, "RO": 24, "SE": 24, "SI": 19, "SK": 24, "SM": 27,
}

// NormalizeIBAN uppercases an IBAN and removes all whitespace, so
// "de89 3704 0044 0532 0130 00" and "DE89370400440532013000" are the
// same account. It does not validate.
func NormalizeIBAN(iban string) string {
	return strings.ToUpper(strings.Join(strings.Fields(iban), ""))
}

// ValidateIBAN checks an IBAN as defined by ISO 13616 and documented
// in docs/sepa-instant-rules.md §4: 2-letter country code + 2 check
// digits + BBAN, 15–34 characters, and the mod-97 remainder must be 1.
// It returns nil for a valid IBAN and a descriptive error otherwise,
// so callers (the API, issue #10) can return the reason to the client.
func ValidateIBAN(iban string) error {
	normalized := NormalizeIBAN(iban)

	if normalized == "" {
		return errors.New("iban: empty")
	}
	if len(normalized) < 15 || len(normalized) > 34 {
		return fmt.Errorf("iban: length %d, must be between 15 and 34 characters", len(normalized))
	}
	if !unicode.IsLetter(rune(normalized[0])) || !unicode.IsLetter(rune(normalized[1])) {
		return errors.New("iban: country code must be two letters")
	}
	if !unicode.IsDigit(rune(normalized[2])) || !unicode.IsDigit(rune(normalized[3])) {
		return errors.New("iban: check digits must be two digits")
	}
	for _, r := range normalized {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return fmt.Errorf("iban: invalid character %q", r)
		}
	}
	if expected, ok := ibanLengths[normalized[:2]]; ok && len(normalized) != expected {
		return fmt.Errorf("iban: length %d for country %s, expected %d", len(normalized), normalized[:2], expected)
	}
	if mod97(normalized) != 1 {
		return errors.New("iban: mod-97 check failed")
	}
	return nil
}

// IsValidIBAN is ValidateIBAN as a boolean, for call sites that only
// need a yes/no answer.
func IsValidIBAN(iban string) bool {
	return ValidateIBAN(iban) == nil
}

// mod97 computes the ISO 13616 check: move the first four characters
// to the end, convert letters to numbers (A=10 … Z=35) and take the
// remainder modulo 97. A valid IBAN gives 1. The remainder is kept
// small at every step, so no big-integer arithmetic is needed.
func mod97(iban string) int {
	rearranged := iban[4:] + iban[:4]
	remainder := 0
	for _, r := range rearranged {
		if unicode.IsDigit(r) {
			remainder = (remainder*10 + int(r-'0')) % 97
			continue
		}
		value := int(r-'A') + 10 // two digits, e.g. D = 13
		remainder = (remainder*10 + value/10) % 97
		remainder = (remainder*10 + value%10) % 97
	}
	return remainder
}
