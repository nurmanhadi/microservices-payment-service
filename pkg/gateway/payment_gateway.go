package gateway

import (
	"fmt"
	"payment-service/internal/dto"
	"payment-service/pkg/enum"
	"strconv"
	"time"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
)

type PaymentGateway interface {
	CreateTransaction(data dto.PaymentAddRequest) (*dto.PaymentResponse, error)
}
type paymentGateway struct {
	client *coreapi.Client
}

func NewPaymentGateway(client *coreapi.Client) PaymentGateway {
	return &paymentGateway{
		client: client,
	}
}
func (g *paymentGateway) CreateTransaction(data dto.PaymentAddRequest) (*dto.PaymentResponse, error) {
	req := &coreapi.ChargeReq{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  data.OrderID,
			GrossAmt: data.TotalAmount,
		},
	}
	if data.PaymentMethod == enum.PAYMENT_BCAVA {
		req.PaymentType = coreapi.PaymentTypeBankTransfer
		req.BankTransfer = &coreapi.BankTransferDetails{
			Bank: midtrans.BankBca,
		}
	}
	if data.PaymentMethod == enum.PAYMENT_QRIS {
		req.PaymentType = coreapi.PaymentTypeQris
		req.Qris = &coreapi.QrisDetails{
			Acquirer: "",
		}
	}
	resp, err := g.client.ChargeTransaction(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != "201" {
		return nil, fmt.Errorf("code: %s, message: %s", resp.StatusCode, resp.StatusMessage)
	}
	newGrossAmount, _ := strconv.ParseFloat(resp.GrossAmount, 64)
	layoutTime := "2006-01-02 15:04:05"
	newTransactionTime, _ := time.Parse(layoutTime, resp.TransactionTime)
	newExpiryTime, _ := time.Parse(layoutTime, resp.ExpiryTime)
	paymentResp := &dto.PaymentResponse{
		ID:                resp.TransactionID,
		OrderID:           resp.OrderID,
		GrossAmount:       newGrossAmount,
		PaymentType:       resp.PaymentType,
		TransactionTime:   newTransactionTime,
		TransactionStatus: resp.TransactionStatus,
		Currency:          resp.Currency,
		Bank:              &resp.VaNumbers[0].Bank,
		VaNumber:          &resp.VaNumbers[0].VANumber,
		Aquirer:           &resp.Acquirer,
		QrString:          &resp.QRString,
		ExpiryTime:        newExpiryTime,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	return paymentResp, nil
}
