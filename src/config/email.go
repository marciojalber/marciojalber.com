// Package config provides lang definition for the application.
package config

// Host to send e-mails.
type emailConfig struct {
	Host        string
	PortTLS     string
	PortSSL     string
	EnableTLS   bool
	DefaultFrom string
}

var Email = emailConfig{
	Host:        "smtp.hostinger.com",
	PortTLS:     "587",
	PortSSL:     "465",
	EnableTLS:   false,
	DefaultFrom: "no-reply@marciojalber.com",
}
