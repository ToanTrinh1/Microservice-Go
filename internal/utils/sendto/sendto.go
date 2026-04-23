package sendto

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"

	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"go.uber.org/zap"
)

// Mailer sends emails using SMTP configuration
type Mailer struct {
	config settings.SMTPSetting
	logger *logger.LoggerZap
}

// NewMailer creates a new Mailer with SMTP config
func NewMailer(config settings.SMTPSetting, log *logger.LoggerZap) *Mailer {
	return &Mailer{config: config, logger: log}
}

type EmailAddress struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}

type Mail struct {
	From    EmailAddress
	To      []string
	Subject string
	Body    string
}

func BuildMessage(mail Mail) string {
	msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	msg += fmt.Sprintf("From: %s\r\n", mail.From.Address)
	msg += fmt.Sprintf("To: %s\r\n", strings.Join(mail.To, ";"))
	msg += fmt.Sprintf("Subject: %s\r\n", mail.Subject)
	msg += fmt.Sprintf("\r\n%s\r\n", mail.Body)
	return msg
}

func (m *Mailer) SendTextEmailOtp(to []string, from string, otp string) error {
	contentEmail := Mail{
		From:    EmailAddress{Address: from, Name: "Test"},
		To:      to,
		Subject: "Otp verification",
		Body:    fmt.Sprintf("Otp: %s", otp),
	}
	messageMail := BuildMessage(contentEmail)
	auth := smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)
	err := smtp.SendMail(m.config.Host+":"+m.config.Port, auth, from, to, []byte(messageMail))
	if err != nil {
		m.logger.Error("Email send failed::", zap.Error(err))
		return err
	}
	return nil
}

func (m *Mailer) SendTemplateEmailOtp(to []string, from string, nameTemplate string, dataTemplate map[string]interface{}) error {
	htmlBody, err := getMailTemplate(nameTemplate, dataTemplate)
	if err != nil {
		return err
	}
	return m.send(to, from, htmlBody)
}

func getMailTemplate(nameTemplate string, dataTemplate map[string]interface{}) (string, error) {
	htmlTemplate := new(bytes.Buffer)
	t := template.Must(template.New(nameTemplate).ParseFiles("templates/emails/" + nameTemplate))
	err := t.Execute(htmlTemplate, dataTemplate)
	if err != nil {
		return "", err
	}
	return htmlTemplate.String(), nil
}

func (m *Mailer) send(to []string, from string, htmlTemplate string) error {
	contentEmail := Mail{
		From:    EmailAddress{Address: from, Name: "Test"},
		To:      to,
		Subject: "Otp verification",
		Body:    htmlTemplate,
	}
	messageMail := BuildMessage(contentEmail)
	auth := smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)
	err := smtp.SendMail(m.config.Host+":"+m.config.Port, auth, from, to, []byte(messageMail))
	if err != nil {
		m.logger.Error("Email send failed::", zap.Error(err))
		return err
	}
	return nil
}
