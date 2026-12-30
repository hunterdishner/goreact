package services

import (
	"fmt"
	"html"
	"strings"

	"github.com/hunterdishner/sillplate/services/email"
)

// EmailWorkflows provides business logic for transactional email.
type EmailWorkflows struct {
	emailService email.Service
}

// NewEmailWorkflows creates a new email workflows handler.
func NewEmailWorkflows(emailService email.Service) *EmailWorkflows {
	return &EmailWorkflows{
		emailService: emailService,
	}
}

// SendWelcomeEmail sends a welcome email to new users.
func (ew *EmailWorkflows) SendWelcomeEmail(userEmail, userName, uiBaseURL string) error {
	subject := "Welcome to Sillplate"
	escapedUserName := html.EscapeString(userName)
	base := strings.TrimSuffix(strings.TrimSpace(uiBaseURL), "/")
	escapedAppURL := html.EscapeString(base)

	body := fmt.Sprintf(`
<html>
<body style="font-family: system-ui, -apple-system, Segoe UI, sans-serif; color: #1a1a1a; line-height: 1.5; margin: 0; padding: 24px; background: #f5f5f4;">
<div style="max-width: 560px; margin: 0 auto; background: #fff; border-radius: 8px; padding: 28px 32px; border: 1px solid #e7e5e4;">
<p style="margin: 0 0 16px;">Hi %s,</p>
<p style="margin: 0 0 16px;">Thanks for signing up. You can open the app any time with the link below.</p>
<p style="margin: 0 0 24px;">
  <a href="%s" style="display: inline-block; background: #292524; color: #fff; padding: 12px 22px; text-decoration: none; border-radius: 6px; font-size: 15px; font-weight: 600;">Open app</a>
</p>
<p style="margin: 0 0 8px; font-size: 14px; color: #57534e;">If the button does not work, copy this link:</p>
<p style="margin: 0; word-break: break-all; font-size: 14px;"><a href="%s" style="color: #44403c;">%s</a></p>
<hr style="border: none; border-top: 1px solid #e7e5e4; margin: 24px 0;">
<p style="margin: 0; color: #a8a29e; font-size: 12px;">This is an automated message.</p>
</div>
</body>
</html>
`, escapedUserName, escapedAppURL, escapedAppURL, escapedAppURL)

	return ew.emailService.SendEmail(userEmail, subject, body)
}

// SendMagicLinkEmail sends a one-time login link.
func (ew *EmailWorkflows) SendMagicLinkEmail(userEmail, verifyURL, uiBaseURL string) error {
	subject := "Your Sillplate login link"
	escapedURL := html.EscapeString(verifyURL)
	_ = strings.TrimSpace(uiBaseURL)

	body := fmt.Sprintf(`
<html>
<body style="font-family: system-ui, -apple-system, Segoe UI, sans-serif; color: #1a1a1a; line-height: 1.5; margin: 0; padding: 24px; background: #f5f5f4;">
<div style="max-width: 560px; margin: 0 auto; background: #fff; border-radius: 8px; padding: 28px 32px; border: 1px solid #e7e5e4;">
<h2 style="margin: 0 0 12px; font-size: 20px;">Sign in</h2>
<p style="margin: 0 0 16px;">Click the button below to sign in. This link expires in <strong>1 hour</strong> and can only be used once.</p>
<p style="margin: 0 0 24px;">
  <a href="%s" style="display: inline-block; background: #292524; color: #fff; padding: 12px 22px; text-decoration: none; border-radius: 6px; font-size: 15px; font-weight: 600;">Sign in</a>
</p>
<p style="margin: 0 0 8px; font-size: 14px; color: #57534e;">Or copy this URL:</p>
<p style="margin: 0; word-break: break-all; font-size: 14px;"><a href="%s" style="color: #44403c;">%s</a></p>
<hr style="border: none; border-top: 1px solid #e7e5e4; margin: 24px 0;">
<p style="margin: 0; color: #a8a29e; font-size: 12px;">If you did not request this link, you can ignore this email.</p>
</div>
</body>
</html>
`, escapedURL, escapedURL, escapedURL)

	return ew.emailService.SendEmail(userEmail, subject, body)
}
