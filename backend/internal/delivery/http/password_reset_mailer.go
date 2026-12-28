package http

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

type SMTPPasswordResetMailConfig struct {
	Host        string
	Port        string
	Username    string
	Password    string
	Encryption  string
	FromAddress string
	FromName    string
	Timeout     time.Duration
}

type SMTPPasswordResetMailer struct {
	config SMTPPasswordResetMailConfig
}

func NewSMTPPasswordResetMailer(config SMTPPasswordResetMailConfig) *SMTPPasswordResetMailer {
	if config.Port == "" {
		config.Port = "2525"
	}
	if config.Encryption == "" {
		config.Encryption = "starttls"
	}
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}
	return &SMTPPasswordResetMailer{config: config}
}

func (m *SMTPPasswordResetMailer) SendPasswordReset(ctx context.Context, recipient, link string) error {
	if m == nil {
		return errors.New("password reset mailer is not configured")
	}
	cfg := m.config
	if cfg.Host == "" || cfg.FromAddress == "" {
		return errors.New("SMTP host and sender address are required")
	}
	if cfg.Encryption != "starttls" && cfg.Encryption != "tls" && cfg.Encryption != "none" {
		return fmt.Errorf("unsupported SMTP encryption mode %q", cfg.Encryption)
	}
	to, err := mail.ParseAddress(recipient)
	if err != nil || to.Address != recipient {
		return errors.New("invalid password reset recipient")
	}
	from, err := mail.ParseAddress(cfg.FromAddress)
	if err != nil || from.Address != cfg.FromAddress {
		return errors.New("invalid password reset sender")
	}

	address := net.JoinHostPort(cfg.Host, cfg.Port)
	dialer := net.Dialer{Timeout: cfg.Timeout}
	connection, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect to SMTP server: %w", err)
	}
	defer connection.Close()

	deadline := time.Now().Add(cfg.Timeout)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	if err := connection.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set SMTP deadline: %w", err)
	}

	if cfg.Encryption == "tls" {
		tlsConnection := tls.Client(connection, &tls.Config{
			ServerName: cfg.Host,
			MinVersion: tls.VersionTLS12,
		})
		if err := tlsConnection.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("establish SMTP TLS connection: %w", err)
		}
		connection = tlsConnection
	}

	client, err := smtp.NewClient(connection, cfg.Host)
	if err != nil {
		return fmt.Errorf("initialize SMTP client: %w", err)
	}
	defer client.Close()

	if cfg.Encryption == "starttls" {
		supported, _ := client.Extension("STARTTLS")
		if !supported {
			return errors.New("SMTP server does not support required STARTTLS")
		}
		if err := client.StartTLS(&tls.Config{
			ServerName: cfg.Host,
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return fmt.Errorf("start SMTP TLS: %w", err)
		}
	}
	if cfg.Username != "" {
		if cfg.Encryption == "none" {
			return errors.New("SMTP authentication requires TLS")
		}
		if err := client.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)); err != nil {
			return fmt.Errorf("authenticate with SMTP server: %w", err)
		}
	}
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open SMTP message: %w", err)
	}
	message := buildPasswordResetMessage(from, to, cfg.FromName, link)
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("send SMTP message: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("finish SMTP transaction: %w", err)
	}
	return nil
}

func buildPasswordResetMessage(from, to *mail.Address, fromName, link string) []byte {
	if strings.TrimSpace(fromName) != "" {
		from = &mail.Address{Name: fromName, Address: from.Address}
	}
	headers := textproto.MIMEHeader{}
	headers.Set("From", from.String())
	headers.Set("To", to.String())
	headers.Set("Subject", "Reset Password Notification")
	headers.Set("MIME-Version", "1.0")
	headers.Set("Content-Type", `text/plain; charset="UTF-8"`)
	headers.Set("Content-Transfer-Encoding", "8bit")

	var message strings.Builder
	for name, values := range headers {
		for _, value := range values {
			message.WriteString(name)
			message.WriteString(": ")
			message.WriteString(value)
			message.WriteString("\r\n")
		}
	}
	message.WriteString("\r\n")
	message.WriteString("Kami menerima permintaan untuk mengatur ulang password akun Anda.\r\n\r\n")
	message.WriteString("Gunakan tautan berikut untuk memilih password baru:\r\n")
	message.WriteString(link)
	message.WriteString("\r\n\r\nTautan ini hanya dapat digunakan sekali dan kedaluwarsa dalam satu jam.\r\n")
	message.WriteString("Jika Anda tidak meminta pengaturan ulang password, abaikan email ini.\r\n")
	return []byte(message.String())
}
