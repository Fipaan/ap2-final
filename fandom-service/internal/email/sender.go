package email

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/smtp"
)

const inviteTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; padding: 20px;">
  <h2>You've been invited to join <strong>{{.GroupName}}</strong>!</h2>
  <p>Click the link below to join the group:</p>
  <a href="{{.InviteLink}}" style="
    background:#6c2bd9;color:white;padding:12px 24px;
    text-decoration:none;border-radius:6px;display:inline-block;">
    Accept Invitation
  </a>
  <p style="color:#888;margin-top:20px;">This link expires in 48 hours.</p>
</body>
</html>
`

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	BaseURL  string // e.g. https://myfandom.com
}

type Sender struct {
	cfg  SMTPConfig
	tmpl *template.Template
}

func NewSender(cfg SMTPConfig) (*Sender, error) {
	tmpl, err := template.New("invite").Parse(inviteTemplate)
	if err != nil {
		return nil, err
	}
	return &Sender{cfg: cfg, tmpl: tmpl}, nil
}

func (s *Sender) SendGroupInvite(_ context.Context, toEmail, inviteToken, groupName string) error {
	inviteLink := fmt.Sprintf("%s/groups/join?token=%s", s.cfg.BaseURL, inviteToken)

	var body bytes.Buffer
	if err := s.tmpl.Execute(&body, map[string]string{
		"GroupName":  groupName,
		"InviteLink": inviteLink,
	}); err != nil {
		return fmt.Errorf("render email template: %w", err)
	}

	msg := buildMIME(s.cfg.From, toEmail, "You're invited to "+groupName, body.String())

	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	if err := smtp.SendMail(addr, auth, s.cfg.From, []string{toEmail}, msg); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

func buildMIME(from, to, subject, htmlBody string) []byte {
	var b bytes.Buffer
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	b.WriteString(fmt.Sprintf("From: %s\r\n", from))
	b.WriteString(fmt.Sprintf("To: %s\r\n", to))
	b.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	b.WriteString("\r\n")
	b.WriteString(htmlBody)
	return b.Bytes()
}
