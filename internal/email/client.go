package email

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	goemail "github.com/jordan-wright/email"
)

type Client struct {
	host     string
	port     string
	username string
	password string
	from     *mail.Address
	apiKey   string
	http     *http.Client
}

func NewConfiguredClient(apiKey, apiFrom, smtpHost, smtpPort, smtpUsername, smtpPassword, smtpFrom string) (*Client, error) {
	if strings.TrimSpace(apiKey) != "" {
		return NewResend(apiKey, apiFrom)
	}
	return NewSMTP(smtpHost, smtpPort, smtpUsername, smtpPassword, smtpFrom)
}

func NewResend(apiKey, from string) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("RESEND_API_KEY must be set")
	}
	fromAddress, err := mail.ParseAddress(strings.TrimSpace(from))
	if err != nil {
		return nil, fmt.Errorf("invalid RESEND_FROM address: %w", err)
	}
	return &Client{
		apiKey: apiKey,
		from:   fromAddress,
		http:   &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func NewSMTP(host, port, username, password, from string) (*Client, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, nil
	}
	if port == "" {
		port = "587"
	}
	if (username == "") != (password == "") {
		return nil, fmt.Errorf("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}
	fromAddress, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_FROM address: %w", err)
	}
	return &Client{host: host, port: port, username: username, password: password, from: fromAddress}, nil
}

func (c *Client) send(to, subject, textBody, htmlBody string) error {
	if c == nil {
		return fmt.Errorf("email client is disabled")
	}
	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("email subject contains a newline")
	}
	if _, err := mail.ParseAddress(to); err != nil {
		return fmt.Errorf("invalid recipient address: %w", err)
	}
	if c.apiKey != "" {
		return c.sendWithResend(to, subject, textBody, htmlBody)
	}

	message := goemail.NewEmail()
	message.From = c.from.String()
	message.To = []string{to}
	message.Subject = subject
	message.Text = []byte(textBody)
	message.HTML = []byte(htmlBody)

	var auth smtp.Auth
	if c.username != "" {
		auth = smtp.PlainAuth("", c.username, c.password, c.host)
	}
	if err := message.SendWithStartTLS(
		net.JoinHostPort(c.host, c.port),
		auth,
		&tls.Config{ServerName: c.host, MinVersion: tls.VersionTLS12},
	); err != nil {
		return fmt.Errorf("send email through SMTP: %w", err)
	}
	return nil
}

func (c *Client) sendWithResend(to, subject, textBody, htmlBody string) error {
	payload, err := json.Marshal(struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
		HTML    string   `json:"html"`
	}{
		From:    c.from.String(),
		To:      []string{to},
		Subject: subject,
		Text:    textBody,
		HTML:    htmlBody,
	})
	if err != nil {
		return fmt.Errorf("encode Resend email: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create Resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send email through Resend API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("Resend API returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}
