package nats

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	nc *nats.Conn
}

func NewPublisher(url string) (*Publisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	return &Publisher{nc: nc}, nil
}

func (p *Publisher) Publish(subject string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return p.nc.Publish(subject, data)
}

func (p *Publisher) Close() {
	p.nc.Drain()
}

// ── Subscriber (for consuming events from other services) ─────────────────────

type Subscriber struct {
	nc *nats.Conn
}

func NewSubscriber(url string) (*Subscriber, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	return &Subscriber{nc: nc}, nil
}

// Subscribe to fandom approval events from admin-service
func (s *Subscriber) SubscribeFandomApproved(handler func(fandomID string)) error {
	_, err := s.nc.Subscribe("admin.fandom.approved", func(msg *nats.Msg) {
		var payload struct {
			FandomID string `json:"id"`
		}
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return
		}
		handler(payload.FandomID)
	})
	return err
}

// Subscribe to user deletion events from admin-service (cleanup user data)
func (s *Subscriber) SubscribeUserDeleted(handler func(userID string)) error {
	_, err := s.nc.Subscribe("admin.user.deleted", func(msg *nats.Msg) {
		var payload struct {
			UserID string `json:"user_id"`
		}
		if err := json.Unmarshal(msg.Data, &payload); err != nil {
			return
		}
		handler(payload.UserID)
	})
	return err
}

func (s *Subscriber) Close() {
	s.nc.Drain()
}
