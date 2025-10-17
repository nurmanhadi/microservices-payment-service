package handler

import (
	"payment-service/internal/dto"
	"payment-service/internal/service"
	"payment-service/pkg/response"

	"github.com/gin-gonic/gin"
)

type PaymentHandler interface {
	CreateTransaction(ctx *gin.Context)
	UpdateTransaction(ctx *gin.Context)
	GetTransactionByOrderID(ctx *gin.Context)
}
type paymentHandler struct {
	paymentService service.PaymentService
}

func NewPaymentHandler(paymentService service.PaymentService) PaymentHandler {
	return &paymentHandler{
		paymentService: paymentService,
	}
}

// CreateTransaction godoc
// @Summary Create a new Transaction
// @Description this endpoint create transaction for syncronous microservice
// @Tags Payments
// @Accept json
// @Produce json
// @Param order body dto.PaymentAddRequest true "Payment add request"
// @Success 201
// @Failure 400
// @Router /payments [post]
func (h *paymentHandler) CreateTransaction(ctx *gin.Context) {
	request := new(dto.PaymentAddRequest)
	if err := ctx.ShouldBind(request); err != nil {
		ctx.Error(response.Except(400, "failed to parse json"))
		return
	}
	result, err := h.paymentService.CreateTransaction(*request)
	if err != nil {
		ctx.Error(err)
		return
	}
	response.Success(ctx, 201, result)
}

// UpdateTransaction godoc
// @Summary Update Transaction
// @Description Endpoint for Midtrans will send HTTP notifications for successful, failed and more payment statuses
// @Tags Payments
// @Accept json
// @Produce json
// @Param payment body dto.MidtransNotification true "Midtrans Notification"
// @Success 200
// @Failure 400
// @Router /payments/update [post]
func (h *paymentHandler) UpdateTransaction(ctx *gin.Context) {
	request := new(dto.MidtransNotification)
	if err := ctx.ShouldBind(request); err != nil {
		ctx.Error(response.Except(400, "failed to parse json"))
		return
	}
	err := h.paymentService.UpdateTransaction(*request)
	if err != nil {
		ctx.Error(err)
		return
	}
	response.Success(ctx, 200, "OK")
}

// GetTransactionByOrderID godoc
// @Summary Get transaction by order id
// @Description Get transaction by order id for microservices
// @Tags Payments
// @Accept json
// @Produce json
// @Param order-id path string true "Order id"
// @Success 200
// @Failure 400
// @Router /payments/{order-id} [get]
func (h *paymentHandler) GetTransactionByOrderID(ctx *gin.Context) {
	orderID := ctx.Param("order-id")
	result, err := h.paymentService.GetTransactionByOrderID(orderID)
	if err != nil {
		ctx.Error(err)
		return
	}
	response.Success(ctx, 200, result)
}
