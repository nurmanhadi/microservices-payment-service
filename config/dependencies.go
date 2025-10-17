package config

import (
	"fmt"
	"log"
	"payment-service/delivery/rest/middleware"
	"payment-service/pkg/env"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

func NewLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	return logger
}
func NewValidator() *validator.Validate {
	validator := validator.New()
	return validator
}
func NewRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorHandling())
	return r
}
func NewBroker() (*amqp.Connection, *amqp.Channel) {
	connStr := fmt.Sprintf("amqp://%s:%s@%s:%s/%s", env.CONF.Broker.Username, env.CONF.Broker.Password, env.CONF.Broker.Host, env.CONF.Broker.Port, env.CONF.Broker.VirtualHost)
	conn, err := amqp.Dial(connStr)
	if err != nil {
		log.Fatalf("failed to connect broker: %s", err.Error())
	}
	// defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("failed to open channel broker: %s", err.Error())
	}
	// defer ch.Close()
	return conn, ch
}
func NewPaymentGateway() *coreapi.Client {
	c := coreapi.Client{}
	c.New(env.CONF.Midtrans.ServerKey, midtrans.Sandbox)
	return &c
}
