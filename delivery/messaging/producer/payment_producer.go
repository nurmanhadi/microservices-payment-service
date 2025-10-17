package producer

import (
	"context"
	"encoding/json"
	"payment-service/internal/dto"
	"payment-service/pkg/env"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type PaymentProducer interface {
	PublishToPaymentExchange(data dto.PaymentEventPublish) error
}
type paymentProducer struct {
	Ch *amqp091.Channel
}

func NewPaymentProducer(Ch *amqp091.Channel) PaymentProducer {
	return &paymentProducer{
		Ch: Ch,
	}
}
func (p *paymentProducer) PublishToPaymentExchange(data dto.PaymentEventPublish) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	ctx, cencel := context.WithTimeout(context.Background(), time.Second*5)
	defer cencel()

	err = p.Ch.PublishWithContext(
		ctx,
		env.CONF.Broker.Exchange.Payment,
		env.CONF.Broker.RouteKey.PaymentUpdated,
		false,
		false,
		amqp091.Publishing{
			Headers: amqp091.Table{
				"source-service": "payment-service",
				"event-type":     "payment.updated",
				"timestamp":      time.Now().Unix(),
			},
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return err
	}
	return nil
}
