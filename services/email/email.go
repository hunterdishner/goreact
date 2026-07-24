package email

import (
	"net/mail"
	"strings"
)

// Service defines the interface for sending emails.
type Service interface {
	SendEmail(to, subject, body string) error
	IsEnabled() bool
}

// ValidateEmail performs basic email validation.
func ValidateEmail(email string) error {
	_, err := NormalizeEmail(email)
	return err
}

// NormalizeEmail parses an email address and returns the canonical mailbox form.
func NormalizeEmail(email string) (string, error) {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return "", err
	}

	return strings.ToLower(addr.Address), nil
}
