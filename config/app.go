package config

import (
	"payment-service/delivery/rest/handler"
	"payment-service/delivery/rest/routes"
	"payment-service/internal/repository"
	"payment-service/internal/service"
	"payment-service/pkg/gateway"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jmoiron/sqlx"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type DependenciesConfig struct {
	DB         *sqlx.DB
	Logger     *logrus.Logger
	Validation *validator.Validate
	Router     *gin.Engine
	Ch         *amqp091.Channel
	Client     *coreapi.Client
}

func Setup(deps *DependenciesConfig) {
	// gateway
	paymentGate := gateway.NewPaymentGateway(deps.Client)

	// repository
	paymentRepo := repository.NewPaymentRepository(deps.DB)

	// service
	paymentServ := service.NewPaymentService(deps.Logger, deps.Validation, paymentGate, paymentRepo)

	// handler
	paymentHand := handler.NewPaymentHandler(paymentServ)

	// route
	route := &routes.RouteConfig{
		Router:         deps.Router,
		PaymentHandler: paymentHand,
	}
	route.Setup()
}
