package email

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/resend/resend-go/v3"
)

// defaultResendFrom is Resend's shared onboarding sender (no verified domain required).
// Override with RESEND_FROM_EMAIL after verifying your domain in Resend.
const defaultResendFrom = "Sillplate <onboarding@resend.dev>"

// ResendService sends email via the Resend HTTP API.
type ResendService struct {
	apiKey       string
	fromOverride string
	client       *resend.Client
}

// NewResend creates a Resend-backed email service.
func NewResend(apiKey, fromOverride string) Service {
	key := strings.TrimSpace(apiKey)
	return &ResendService{
		apiKey:       key,
		fromOverride: strings.TrimSpace(fromOverride),
		client:       resend.NewClient(key),
	}
}

func (r *ResendService) from() string {
	if r.fromOverride != "" {
		return r.fromOverride
	}
	return defaultResendFrom
}

func (r *ResendService) SendEmail(to, subject, body string) error {
	if !r.IsEnabled() {
		log.Printf("[email] Skipping send (Resend not configured): to=%s, subject=%s", to, subject)
		return nil
	}

	normalizedTo, err := NormalizeEmail(to)
	if err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
	}

	safeSubject, err := sanitizeSubjectLine(subject)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	params := &resend.SendEmailRequest{
		From:    r.from(),
		To:      []string{normalizedTo},
		Subject: safeSubject,
		Html:    body,
	}

	resp, err := r.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return fmt.Errorf("resend send: %w", err)
	}

	log.Printf("[email] Resend sent id=%s to %s: %s", resp.Id, normalizedTo, safeSubject)
	return nil
}

func sanitizeSubjectLine(subject string) (string, error) {
	if strings.ContainsAny(subject, "\r\n") {
		return "", fmt.Errorf("invalid subject: contains newline characters")
	}
	return subject, nil
}

func (r *ResendService) IsEnabled() bool {
	return r.apiKey != ""
}
