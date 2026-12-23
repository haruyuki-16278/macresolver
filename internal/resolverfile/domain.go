package resolverfile

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	domainMaxLength = 253
	labelMaxLength  = 63
	punyPrefix      = "xn--"
)

// normalizeDomain trims and lowercases input, removes exactly one trailing dot,
// and validates the result as an ASCII DNS name. Single-label names and names
// under .local are rejected unless force is true.
func normalizeDomain(input string, force bool) (string, error) {
	s := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(input)), ".")
	if s == "" {
		return "", errors.New("domain must not be empty")
	}
	if len(s) > domainMaxLength {
		return "", fmt.Errorf("domain %q exceeds %d characters", input, domainMaxLength)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.') {
			return "", fmt.Errorf("domain %q contains invalid character %q", input, c)
		}
	}

	labels := strings.Split(s, ".")
	for _, label := range labels {
		if err := validateDomainLabel(label); err != nil {
			return "", fmt.Errorf("domain %q: %w", input, err)
		}
	}

	if (len(labels) == 1 || labels[len(labels)-1] == "local") && !force {
		return "", fmt.Errorf("domain %q is a single-label or .local name; use force to allow it", input)
	}
	return s, nil
}

// NormalizeDomain validates and normalizes a domain for CLI use.
func NormalizeDomain(input string, force bool) (string, error) {
	return normalizeDomain(input, force)
}

func validateDomainLabel(label string) error {
	if label == "" {
		return errors.New("empty label")
	}
	if len(label) > labelMaxLength {
		return fmt.Errorf("label exceeds %d characters", labelMaxLength)
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return errors.New("label must not start or end with a hyphen")
	}
	if strings.HasPrefix(label, punyPrefix) {
		return validatePunycodeLabel(label[len(punyPrefix):])
	}
	return nil
}

func validatePunycodeLabel(encoded string) error {
	if encoded == "" {
		return errors.New("punycode label has no encoded part")
	}
	decoded, err := punycodeDecode(encoded)
	if err != nil {
		return fmt.Errorf("invalid punycode label: %w", err)
	}
	if !slices.ContainsFunc(decoded, func(r rune) bool { return r > 0x7F }) {
		return errors.New("invalid punycode label: decodes to ASCII only")
	}
	return nil
}

// Punycode parameters from RFC 3492.
const (
	punyBase        = 36
	punyTMin        = 1
	punyTMax        = 26
	punySkew        = 38
	punyDamp        = 700
	punyInitialBias = 72
	punyInitialN    = 0x80
	punyMaxRune     = 0x10FFFF
	punyMaxValue    = 1<<31 - 1
)

// punycodeDecode decodes the part of an ACE label after "xn--" (RFC 3492).
// The input must be ASCII; it is checked by the caller.
func punycodeDecode(s string) ([]rune, error) {
	var out []rune
	pos := 0
	if basicEnd := strings.LastIndexByte(s, '-'); basicEnd > 0 {
		for i := 0; i < basicEnd; i++ {
			out = append(out, rune(s[i]))
		}
		pos = basicEnd + 1
	}

	n, i, bias := punyInitialN, 0, punyInitialBias
	for pos < len(s) {
		oldI, w := i, 1
		for k := punyBase; ; k += punyBase {
			if pos >= len(s) {
				return nil, errors.New("truncated encoding")
			}
			digit, ok := punycodeDigit(s[pos])
			if !ok {
				return nil, fmt.Errorf("invalid digit %q", s[pos])
			}
			pos++
			if digit > (punyMaxValue-i)/w {
				return nil, errors.New("value overflow")
			}
			i += digit * w

			t := min(max(k-bias, punyTMin), punyTMax)
			if digit < t {
				break
			}
			if w > punyMaxValue/(punyBase-t) {
				return nil, errors.New("value overflow")
			}
			w *= punyBase - t
		}

		count := len(out) + 1
		bias = punycodeAdapt(i-oldI, count, oldI == 0)
		if i/count > punyMaxRune-n {
			return nil, errors.New("code point out of range")
		}
		n += i / count
		i %= count
		if n > punyMaxRune || (n >= 0xD800 && n <= 0xDFFF) {
			return nil, errors.New("code point out of range")
		}
		out = slices.Insert(out, i, rune(n))
		i++
	}
	return out, nil
}

func punycodeDigit(c byte) (int, bool) {
	switch {
	case c >= 'a' && c <= 'z':
		return int(c - 'a'), true
	case c >= 'A' && c <= 'Z':
		return int(c - 'A'), true
	case c >= '0' && c <= '9':
		return int(c-'0') + 26, true
	}
	return 0, false
}

func punycodeAdapt(delta, numPoints int, firstTime bool) int {
	if firstTime {
		delta /= punyDamp
	} else {
		delta /= 2
	}
	delta += delta / numPoints
	k := 0
	for delta > ((punyBase-punyTMin)*punyTMax)/2 {
		delta /= punyBase - punyTMin
		k += punyBase
	}
	return k + (punyBase-punyTMin+1)*delta/(delta+punySkew)
}
