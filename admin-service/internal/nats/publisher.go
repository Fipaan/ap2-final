package nats

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
)

const (
	SubjectFandomApproved  = "fandom.approved"
	SubjectFandomRejected  = "fandom.rejected"
	SubjectUserDeleted     = "user.deleted"
	SubjectMessageDeleted  = "message.deleted"
)

type Publisher struct{ nc *nats.Conn }

func NewPublisher(url string) (*Publisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	return &Publisher{nc}, nil
}

func (p *Publisher) Close() { p.nc.Close() }

func (p *Publisher) PublishFandomApproved(fandomID string) error {
	data, _ := json.Marshal(map[string]string{"fandom_id": fandomID})
	return p.nc.Publish(SubjectFandomApproved, data)
}

func (p *Publisher) PublishFandomRejected(fandomID string) error {
	data, _ := json.Marshal(map[string]string{"fandom_id": fandomID})
	return p.nc.Publish(SubjectFandomRejected, data)
}

func (p *Publisher) PublishUserDeleted(userID string) error {
	data, _ := json.Marshal(map[string]string{"user_id": userID})
	return p.nc.Publish(SubjectUserDeleted, data)
}

func (p *Publisher) PublishMessageDeleted(messageID string) error {
	data, _ := json.Marshal(map[string]string{"message_id": messageID})
	return p.nc.Publish(SubjectMessageDeleted, data)
}

var _ domain.EventPublisher = (*Publisher)(nil)
