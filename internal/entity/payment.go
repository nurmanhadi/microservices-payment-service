package entity

import "time"

type Payment struct {
	ID                string    `db:"id"`
	OrderID           string    `db:"order_id"`
	GrossAmount       float64   `db:"gross_amount"`
	PaymentType       string    `db:"payment_type"`
	TransactionTime   time.Time `db:"transaction_time"`
	TransactionStatus string    `db:"transaction_status"`
	Currency          string    `db:"currency"`
	Bank              *string   `db:"bank"`
	VaNumber          *string   `db:"va_number"`
	Aquirer           *string   `db:"aquirer"`
	QrString          *string   `db:"qr_string"`
	ExpiryTime        time.Time `db:"expiry_time"`
	CreatedAt         time.Time `db:"created_at"`
	UpdatedAt         time.Time `db:"updated_at"`
}
