package emailvalidator

import (
	"regexp"
	"strings"
)

// Tester is the same regex used in the original JS package (manishsaraan/email-validator).
var Tester = regexp.MustCompile("^[-!#$%&'*+/0-9=?A-Z^_a-z`{|}~](\\.?[-!#$%&'*+/0-9=?A-Z^_a-z`{|}~])*@[a-zA-Z0-9](-*\\.?[a-zA-Z0-9])*\\.[a-zA-Z](-?[a-zA-Z0-9])+$")

// Validate checks whether email is valid using the same logic as
// the manishsaraan/email-validator npm package.
func Validate(email string) bool {
	if email == "" {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	account := parts[0]
	address := parts[1]

	if len(account) > 64 {
		return false
	}
	if len(address) > 255 {
		return false
	}

	for _, part := range strings.Split(address, ".") {
		if len(part) > 63 {
			return false
		}
	}

	return Tester.MatchString(email)
}
