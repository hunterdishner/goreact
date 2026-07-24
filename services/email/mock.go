package email

import (
	"log"
)

// MockService logs emails instead of sending them.
type MockService struct{}

// NewMock creates a mock email service used when Resend is not configured.
func NewMock() Service {
	return &MockService{}
}

func (m *MockService) SendEmail(to, subject, body string) error {
	if err := ValidateEmail(to); err != nil {
		return err
	}

	log.Printf("[email] MOCK (disabled): to=%s, subject=%s", to, subject)
	return nil
}

func (m *MockService) IsEnabled() bool {
	return false
}
