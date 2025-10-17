package repository

import (
	"payment-service/internal/entity"

	"github.com/jmoiron/sqlx"
)

type PaymentRepository interface {
	Insert(payment entity.Payment) error
	UpdateStatusByOrderID(orderID string, status string) error
	FindByOrderID(orderID string) (*entity.Payment, error)
}
type paymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) PaymentRepository {
	return &paymentRepository{db: db}
}
func (r *paymentRepository) Insert(payment entity.Payment) error {
	query := `INSERT INTO payments (
	id,
	order_id,
	gross_amount,
	payment_type,
	transaction_time,
	transaction_status,
	currency,
	bank,
	va_number,
	aquirer,
	qr_string,
	expiry_time,
	created_at,
	updated_at) VALUES ($1,$2,$3,$4,$5, $6,$7,$8,$9,$10,$11,$12,$13,$14)`
	_, err := r.db.Exec(query, payment.ID, payment.OrderID, payment.GrossAmount, payment.PaymentType,
		payment.TransactionTime, payment.TransactionStatus, payment.Currency, payment.Bank,
		payment.VaNumber, payment.Aquirer, payment.QrString, payment.ExpiryTime, payment.CreatedAt, payment.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}
func (r *paymentRepository) UpdateStatusByOrderID(orderID string, status string) error {
	_, err := r.db.Exec("UPDATE payments SET transaction_status = $1 WHERE order_id = $2", status, orderID)
	if err != nil {
		return err
	}
	return nil
}
func (r *paymentRepository) FindByOrderID(orderID string) (*entity.Payment, error) {
	payment := new(entity.Payment)
	err := r.db.Get(payment, "SELECT * FROM payments WHERE order_id = $1", orderID)
	if err != nil {
		return nil, err
	}
	return payment, nil
}
