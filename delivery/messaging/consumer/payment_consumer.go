package consumer

import (
	"encoding/json"
	"payment-service/internal/dto"
	"payment-service/pkg/env"

	"github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type PaymentConsumer interface {
	GetOrderCreated()
}
type paymentConsumer struct {
	logger *logrus.Logger
	ch     *amqp091.Channel
}

func NewPaymentConsumer(logger *logrus.Logger, ch *amqp091.Channel) PaymentConsumer {
	return &paymentConsumer{
		logger: logger,
		ch:     ch,
	}
}
func (c *paymentConsumer) GetOrderCreated() {
	msgs, err := c.ch.Consume(
		env.CONF.Broker.Queue.PaymentConsumer,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		c.logger.WithError(err).Error("failed to get order created")
	}
	go func() {
		for d := range msgs {
			order := new(dto.PaymentResponse)
			err := json.Unmarshal(d.Body, order)
			if err != nil {
				c.logger.WithError(err).Error("failed to unmarshal json")
			}
		}
	}()
}
