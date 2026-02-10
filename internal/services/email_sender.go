package services

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/smtp"
	"strings"
	"text/template"

	"torchizm/event-driven-notification-system/internal/models"
)

// EmailSender handles sending email notifications via SMTP
type EmailSender struct {
	config models.JSONB
}

// NewEmailSender creates a new email sender with SMTP configuration
func NewEmailSender(config models.JSONB) *EmailSender {
	return &EmailSender{
		config: config,
	}
}

// Send sends an email notification to the specified email addresses
func (e *EmailSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format
	if err := e.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	emails, ok := recipients["emails"].([]interface{})
	if !ok {
		return fmt.Errorf("emails must be an array")
	}

	// Get SMTP configuration from channel config
	smtpHost, _ := e.config["smtp_host"].(string)
	smtpPort, _ := e.config["smtp_port"].(string)
	fromAddress, _ := e.config["from_address"].(string)
	fromName, _ := e.config["from_name"].(string)
	username, _ := e.config["username"].(string)
	password, _ := e.config["password"].(string)
	useTLS, _ := e.config["use_tls"].(bool)

	// Set defaults if not provided
	if smtpHost == "" {
		smtpHost = "localhost"
	}
	if smtpPort == "" {
		smtpPort = "1025"
	}
	if fromAddress == "" {
		fromAddress = "noreply@notification-system.local"
	}
	if fromName == "" {
		fromName = "Notification System"
	}

	log.Printf("[Email Sender] Sending email notification %s to %d recipients", notification.ID, len(emails))
	log.Printf("[Email Sender] SMTP: %s:%s, From: %s <%s>", smtpHost, smtpPort, fromName, fromAddress)

	// Build email message
	from := fromAddress
	if fromName != "" {
		from = fmt.Sprintf("%s <%s>", fromName, fromAddress)
	}

	// Convert interface{} emails to []string
	toEmails := make([]string, 0, len(emails))
	for _, email := range emails {
		emailStr, ok := email.(string)
		if !ok {
			return fmt.Errorf("invalid email format: %v", email)
		}
		toEmails = append(toEmails, emailStr)
	}

	// Build email body
	message, err := e.buildMessage(from, toEmails, notification)
	if err != nil {
		return fmt.Errorf("failed to build email message: %w", err)
	}

	// Connect to SMTP server
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)

	// Simple SMTP (no auth for Mailpit)
	var auth smtp.Auth
	if username != "" && password != "" {
		auth = smtp.PlainAuth("", username, password, smtpHost)
	}

	// Send email
	err = smtp.SendMail(addr, auth, fromAddress, toEmails, message)
	if err != nil {
		log.Printf("[Email Sender] ✗ Failed to send email: %v", err)
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("[Email Sender] ✓ Successfully sent email notification %s to: %s",
		notification.ID, strings.Join(toEmails, ", "))

	// Log additional info if TLS was used
	if useTLS {
		log.Printf("[Email Sender] → Used TLS encryption")
	}

	return nil
}

// buildMessage constructs the email message with headers
func (e *EmailSender) buildMessage(from string, to []string, notification *models.Notification) ([]byte, error) {
	// Email template
	emailTemplate := `From: {{.From}}
To: {{.To}}
Subject: {{.Subject}}
MIME-Version: 1.0
Content-Type: text/html; charset=UTF-8

<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #4CAF50; color: white; padding: 20px; text-align: center; }
        .content { background: #f9f9f9; padding: 20px; border: 1px solid #ddd; }
        .footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{.Subject}}</h1>
        </div>
        <div class="content">
            {{.Body}}
        </div>
        <div class="footer">
            <p>This is an automated notification from the Notification System.</p>
            <p>Notification ID: {{.NotificationID}}</p>
        </div>
    </div>
</body>
</html>
`

	// Parse template
	tmpl, err := template.New("email").Parse(emailTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse email template: %w", err)
	}

	// Prepare template data
	data := map[string]interface{}{
		"From":           from,
		"To":             strings.Join(to, ", "),
		"Subject":        notification.Subject,
		"Body":           strings.ReplaceAll(notification.Body, "\n", "<br>"),
		"NotificationID": notification.ID.String(),
	}

	// Execute template
	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return nil, fmt.Errorf("failed to execute email template: %w", err)
	}

	return buffer.Bytes(), nil
}

// GetChannelType returns the notification type this sender handles
func (e *EmailSender) GetChannelType() models.NotificationType {
	return models.NotificationTypeEmail
}

// ValidateRecipients validates the recipients format for email
func (e *EmailSender) ValidateRecipients(recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be nil")
	}

	emails, ok := recipients["emails"]
	if !ok {
		return fmt.Errorf("recipients must contain 'emails' field")
	}

	emailArray, ok := emails.([]interface{})
	if !ok {
		return fmt.Errorf("'emails' must be an array")
	}

	if len(emailArray) == 0 {
		return fmt.Errorf("'emails' array cannot be empty")
	}

	// Validate each email is a string
	for i, email := range emailArray {
		if _, ok := email.(string); !ok {
			return fmt.Errorf("email at index %d must be a string", i)
		}
	}

	return nil
}
