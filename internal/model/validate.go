package model

import (
	"fmt"
	"strings"
)

func ValidCode(v string) bool {
	if len(v) < 2 || len(v) > 48 {
		return false
	}
	for _, r := range v {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func RequireCode(label, v string) error {
	if !ValidCode(v) {
		return fmt.Errorf("%w: %s must be 2-48 letters, digits, - or _", ErrInvalid, label)
	}
	return nil
}

func RequireText(label, v string, max int) error {
	if strings.TrimSpace(v) == "" || len(v) > max {
		return fmt.Errorf("%w: %s required and limited to %d bytes", ErrInvalid, label, max)
	}
	return nil
}

func UniqueStrings(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			return false
		}
		if _, ok := seen[value]; ok {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}
