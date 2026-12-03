package domain

import (
	"errors"
	"regexp"
	"strings"
)

var nonDigits = regexp.MustCompile(`\D`)

// ErrPhoneNeedsCountry: a number that isn't Sri Lankan and has no country code.
var ErrPhoneNeedsCountry = errors.New("add the country code for numbers outside Sri Lanka, for example +86 138 0013 8000 (China) or +91 98765 43210 (India)")

// NormalizePhone returns a phone number in E.164 form (+ and digits).
//
// Sri Lankan numbers are accepted in every common form: 077 123 4567,
// 77 123 4567, 94771234567, +94 77 123 4567 and 0094 77 123 4567.
// Other countries need their country code (+ or 00). China (+86) and India
// (+91) mobile numbers are checked for the right length; other countries
// only for a plausible E.164 length.
func NormalizePhone(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", errors.New("enter a mobile number")
	}
	d := nonDigits.ReplaceAllString(p, "")
	intl := strings.HasPrefix(p, "+")
	if !intl && strings.HasPrefix(d, "00") {
		d, intl = d[2:], true
	}
	if !intl {
		switch {
		case len(d) == 10 && strings.HasPrefix(d, "0"): // 077 123 4567
			d = "94" + d[1:]
		case len(d) == 9 && d[0] != '0': // 77 123 4567
			d = "94" + d
		case len(d) == 11 && strings.HasPrefix(d, "94"),
			len(d) == 13 && strings.HasPrefix(d, "86"),
			len(d) == 12 && strings.HasPrefix(d, "91"): // country code without the +
		default:
			return "", ErrPhoneNeedsCountry
		}
	}
	switch {
	case strings.HasPrefix(d, "94"):
		if rest := d[2:]; len(rest) != 9 || rest[0] == '0' {
			return "", errors.New("a Sri Lankan number has 9 digits after +94, like +94 77 123 4567")
		}
	case strings.HasPrefix(d, "86"):
		if rest := d[2:]; len(rest) != 11 || rest[0] != '1' {
			return "", errors.New("a Chinese mobile number has 11 digits after +86, starting with 1")
		}
	case strings.HasPrefix(d, "91"):
		if rest := d[2:]; len(rest) != 10 || !strings.ContainsRune("6789", rune(rest[0])) {
			return "", errors.New("an Indian mobile number has 10 digits after +91, starting with 6, 7, 8 or 9")
		}
	default:
		if len(d) < 8 || len(d) > 15 || d[0] == '0' {
			return "", errors.New("that doesn't look like a valid international number")
		}
	}
	return "+" + d, nil
}
