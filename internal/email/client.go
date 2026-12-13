package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"

	goemail "github.com/jordan-wright/email"
)

type Client struct {
	host     string
	port     string
	username string
	password string
	from     *mail.Address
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
