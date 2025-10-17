package routes

import (
	"payment-service/delivery/rest/handler"

	"github.com/gin-gonic/gin"
)

type RouteConfig struct {
	Router         *gin.Engine
	PaymentHandler handler.PaymentHandler
}

func (r *RouteConfig) Setup() {
	api := r.Router.Group("/api")

	payment := api.Group("/payments")
	payment.POST("/", r.PaymentHandler.CreateTransaction)
	payment.POST("/update", r.PaymentHandler.UpdateTransaction)
	payment.GET("/:order-id", r.PaymentHandler.GetTransactionByOrderID)
}
