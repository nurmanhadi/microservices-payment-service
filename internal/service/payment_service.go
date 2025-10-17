package service

import (
	"database/sql"
	"payment-service/delivery/messaging/producer"
	"payment-service/internal/dto"
	"payment-service/internal/entity"
	"payment-service/internal/repository"
	"payment-service/pkg/enum"
	"payment-service/pkg/gateway"
	"payment-service/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type PaymentService interface {
	CreateTransaction(request dto.PaymentAddRequest) (*dto.PaymentResponse, error)
	UpdateTransaction(request dto.MidtransNotification) error
	GetTransactionByOrderID(orderID string) (*dto.PaymentResponse, error)
}
type paymentService struct {
	logger            *logrus.Logger
	validation        *validator.Validate
	paymentGateway    gateway.PaymentGateway
	paymentSepository repository.PaymentRepository
	paymentProducer   producer.PaymentProducer
}

func NewPaymentService(logger *logrus.Logger, validation *validator.Validate, paymentGateway gateway.PaymentGateway, paymentSepository repository.PaymentRepository, paymentProducer producer.PaymentProducer) PaymentService {
	return &paymentService{
		logger:            logger,
		validation:        validation,
		paymentGateway:    paymentGateway,
		paymentSepository: paymentSepository,
		paymentProducer:   paymentProducer,
	}
}
func (s *paymentService) CreateTransaction(request dto.PaymentAddRequest) (*dto.PaymentResponse, error) {
	if err := s.validation.Struct(&request); err != nil {
		s.logger.WithError(err).Warn("failed to validation create transaction")
		return nil, err
	}
	resp, err := s.paymentGateway.CreateTransaction(request)
	if err != nil {
		s.logger.WithError(err).Error("failed to create transaction payment gateway")
		return nil, err
	}
	payment := entity.Payment(*resp)
	if err := s.paymentSepository.Insert(payment); err != nil {
		s.logger.WithError(err).Error("failed to insert payment")
		return nil, err
	}

	return resp, nil
}
func (s *paymentService) UpdateTransaction(request dto.MidtransNotification) error {
	if err := s.validation.Struct(&request); err != nil {
		s.logger.WithError(err).Warn("failed to validation update transaction")
		return err
	}
	if request.TransactionStatus == string(enum.STATUS_SETTLEMENT) {
		if err := s.paymentSepository.UpdateStatusByOrderID(request.OrderID, request.TransactionStatus); err != nil {
			s.logger.WithError(err).Error("failed to update transaction by order id")
			return err
		}
		go func() {
			data := &dto.PaymentEventPublish{
				OrderID:           request.OrderID,
				TransactionStatus: request.TransactionStatus,
			}
			err := s.paymentProducer.PublishToPaymentExchange(*data)
			if err != nil {
				s.logger.WithError(err).Error("failed to publish to payment exchange")
				return
			}
		}()
	}
	return nil
}
func (s *paymentService) GetTransactionByOrderID(orderID string) (*dto.PaymentResponse, error) {
	payment, err := s.paymentSepository.FindByOrderID(orderID)
	if err != nil {
		if err == sql.ErrNoRows {
			s.logger.WithError(err).Warn("payment not found")
			return nil, response.Except(404, "payment not found")
		}
		s.logger.WithError(err).Warn("failed to find by order id")
		return nil, err
	}
	resp := dto.PaymentResponse(*payment)
	return &resp, nil
}
