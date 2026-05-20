package email

import (
	"fmt"
	"net/smtp"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
)

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	BaseURL  string
}

type Sender struct {
	cfg SMTPConfig
}

func NewSender(cfg SMTPConfig) (*Sender, error) {
	return &Sender{cfg}, nil
}

func (s *Sender) SendVerification(to, username, token string) error {
	link := fmt.Sprintf("%s/verify?token=%s", s.cfg.BaseURL, token)
	body := fmt.Sprintf("Subject: Verify your email\r\n\r\nHi %s,\r\n\nClick to verify:\r\n%s\r\n", username, link)

	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, auth, s.cfg.From, []string{to}, []byte(body))
}

// SenderInterface allows stubbing in tests
type SenderInterface interface {
	SendVerification(to, username, token string) error
}

var _ domain.EmailSender = (*Sender)(nil)
