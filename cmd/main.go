package main

import (
	"payment-service/config"
	"payment-service/config/database"
	"payment-service/pkg/env"

	docs "payment-service/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Payment Service API
// @version 1.0
// @description This is the payment Service for managing transaction with payment gateway midtrans.
// @BasePath /api
func main() {
	env.Setup()
	db := database.NewSql()
	defer db.Close()
	conn, ch := config.NewBroker()
	defer conn.Close()
	defer ch.Close()
	logger := config.NewLogger()
	validation := config.NewValidator()
	client := config.NewPaymentGateway()
	r := config.NewRouter()
	config.Setup(&config.DependenciesConfig{
		DB:         db,
		Ch:         ch,
		Logger:     logger,
		Validation: validation,
		Router:     r,
		Client:     client,
	})

	docs.SwaggerInfo.BasePath = "/api"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	err := r.Run("0.0.0.0:8083")
	if err != nil {
		logger.WithError(err).Error("failed to start server")
	}
}
