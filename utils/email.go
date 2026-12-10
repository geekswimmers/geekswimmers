package utils

import (
	"log"
	"net"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")

// IsEmailAddress just verify if the address looks like an email address.
func IsEmailAddress(addr string) bool {
	if len(addr) < 3 && len(addr) > 254 {
		return false
	}

	if !emailRegex.MatchString(addr) {
		return false
	}

	return true
}

// IsEmailAddressValid in addition to check if the address look like an email address,
// it also checks if the domain has a valid MX record.
func IsEmailAddressValid(addr string) bool {
	if !IsEmailAddress(addr) {
		return false
	}

	parts := strings.Split(addr, "@")
	mx, err := net.LookupMX(parts[1])
	if err != nil {
		log.Printf("Error validating email: %v", err)
		return true
	}

	if len(mx) == 0 {
		return false
	}

	return true
}
