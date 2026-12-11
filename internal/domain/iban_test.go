package domain

import (
	"strings"
	"testing"
)

func TestNormalizeIBAN(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"DE89 3704 0044 0532 0130 00", "DE89370400440532013000"},
		{"de89 3704 0044 0532 0130 00", "DE89370400440532013000"},
		{"DE89370400440532013000", "DE89370400440532013000"},
		{"", ""},
	}
	for _, c := range cases {
		if got := NormalizeIBAN(c.in); got != c.want {
			t.Errorf("NormalizeIBAN(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestValidateIBANValid(t *testing.T) {
	// Well-known valid IBANs (ISO 13616 examples and the ones in
	// docs/sepa-instant-rules.md §4), in spaced, unspaced and
	// lowercase form — all three must be accepted.
	valid := []string{
		"DE89 3704 0044 0532 0130 00",
		"DE89370400440532013000",
		"de89 3704 0044 0532 0130 00",
		"FR14 2004 1010 0505 0001 3M02 606",
		// Note: the PT example in docs/sepa-instant-rules.md §4
		// ("PT50 0000…") is a format example only — its mod-97
		// remainder is 71, not 1. PT77 is the valid check for an
		// all-zero Portuguese BBAN.
		"PT77 0000 0000 0000 0000 0000 0",
		"GB29 NWBK 6016 1331 9268 19",
		"ES91 2100 0418 4502 0005 1332",
		"IT60 X054 2811 1010 0000 0123 456",
		"NL91 ABNA 0417 1643 00",
		"CH93 0076 2011 6238 5295 7",
	}
	for _, iban := range valid {
		if err := ValidateIBAN(iban); err != nil {
			t.Errorf("ValidateIBAN(%q) = %v, want nil", iban, err)
		}
		if !IsValidIBAN(iban) {
			t.Errorf("IsValidIBAN(%q) = false, want true", iban)
		}
	}
}

func TestValidateIBANInvalid(t *testing.T) {
	invalid := []string{
		"",                                   // empty
		"DE89 3704 0044 0532 0130 01",        // last digit changed: mod-97 fails
		"DE88 3704 0044 0532 0130 00",        // check digits changed: mod-97 fails
		"FR14 2004 1010 0505 0001 3M02 607",  // last digit changed: mod-97 fails
		"DE89 3704 0044 0532 0130 0",         // 21 chars: wrong length for DE (22)
		"DE89 3704 0044 0532 0130 000",       // 23 chars: wrong length for DE (22)
		"DE89 3704",                          // too short (< 15)
		"DE89370400440532013000123456789012", // too long (> 34)
		"1289 3704 0044 0532 0130 00",        // country code is not letters
		"DE8A 3704 0044 0532 0130 00",        // check digits are not digits
		"DE89-3704-0044-0532-0130-00",        // invalid character '-'
		"DE89 3704 0044 0532 0130 0!",        // invalid character '!'
	}
	for _, iban := range invalid {
		if err := ValidateIBAN(iban); err == nil {
			t.Errorf("ValidateIBAN(%q) = nil, want an error", iban)
		}
		if IsValidIBAN(iban) {
			t.Errorf("IsValidIBAN(%q) = true, want false", iban)
		}
	}
}

func TestValidateIBANErrorMentionsReason(t *testing.T) {
	err := ValidateIBAN("DE89 3704 0044 0532 0130 01")
	if err == nil || !strings.Contains(err.Error(), "mod-97") {
		t.Errorf("expected a mod-97 error, got %v", err)
	}
	if err := ValidateIBAN(""); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("expected an empty error, got %v", err)
	}
}
