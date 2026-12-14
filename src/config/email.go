// Package config provides lang definition for the application.
package config

// Host to send e-mails.
const (
	EmailHost      string = "smtp.hostinger.com"
	EmailPortTLS   string = "587"
	EmailPortSSL   string = "465"
	EmailEnableTLS bool   = false

	EmailDefaultFrom string = "no-reply@marciojalber.com"
)
