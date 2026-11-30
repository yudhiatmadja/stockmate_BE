package utils

import (
	"fmt"
	"net/smtp"
	"strings"

	"stockmate-backend/config"
)

// MailConfig reads SMTP settings from env at call time.
func mailConfig() (host, port, user, pass, from string, enabled bool) {
	host = config.App.SMTPHost
	port = config.App.SMTPPort
	user = config.App.SMTPUser
	pass = config.App.SMTPPass
	from = config.App.SMTPFrom
	if from == "" {
		from = user
	}
	enabled = config.App.DigestEnabled && host != "" && user != ""
	return
}

// SendMail sends an HTML email via SMTP. Returns error when disabled or failed.
func SendMail(to, subject, htmlBody string) error {
	host, port, user, pass, from, enabled := mailConfig()
	if !enabled {
		return fmt.Errorf("email digest tidak aktif (SMTP belum dikonfigurasi)")
	}
	if to == "" {
		return fmt.Errorf("tujuan email kosong")
	}
	headers := map[string]string{
		"From":         from,
		"To":           to,
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": `text/html; charset="UTF-8"`,
	}
	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(k + ": " + v + "\r\n")
	}
	msg.WriteString("\r\n" + htmlBody)
	addr := host + ":" + port
	auth := smtp.PlainAuth("", user, pass, host)
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}

// DigestEnabled reports whether weekly digest can be sent.
func DigestEnabled() bool {
	_, _, _, _, _, enabled := mailConfig()
	return enabled
}
