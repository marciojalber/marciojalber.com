package messages

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/marciojalber/marciojalber.com/config"
)

func SendEmail(to, subject, msg string) error {
	var port string
	if config.Email.EnableTLS {
		port = config.Email.PortTLS
	} else {
		port = config.Email.PortSSL
	}

	from := config.Email.DefaultFrom
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")

	if user == "" {
		return errors.New("SMTP_USER is not set")
	}

	if pass == "" {
		return errors.New("SMTP_PASSWORD is not set")
	}

	if to == "" {
		return errors.New("recipient address is empty")
	}

	tlsConfig := &tls.Config{
		ServerName: config.Email.Host,
		MinVersion: tls.VersionTLS12,
	}
	dialer := &net.Dialer{
		Timeout: 15 * time.Second,
	}

	conn, err := tls.DialWithDialer(
		dialer,
		"tcp",
		net.JoinHostPort(config.Email.Host, port),
		tlsConfig,
	)
	if err != nil {
		return fmt.Errorf("TLS connection failed: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, config.Email.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	auth := smtp.PlainAuth("", user, pass, config.Email.Host)
	if err = client.Auth(auth); err != nil {
		// return fmt.Errorf("SMTP authentication failed: %w", err)
		return err
	}

	if err = client.Mail(user); err != nil {
		// return fmt.Errorf("sender rejected: %w", err)
		return err
	}

	if err = client.Rcpt(to); err != nil {
		// return fmt.Errorf("recipient rejected: %w", err)
		return err
	}

	writer, err := client.Data()
	if err != nil {
		// return fmt.Errorf("opening message body failed: %w", err)
		return err
	}

	message := buildMessage(from, to, subject, msg)
	if _, err = writer.Write([]byte(message)); err != nil {
		return err
	}

	if err = writer.Close(); err != nil {
		return err
	}

	return client.Quit()
}

func buildMessage(from, to, subject, body string) string {
	// Keep headers separated by CRLF as required by SMTP.
	return strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		body,
	}, "\r\n")
}
