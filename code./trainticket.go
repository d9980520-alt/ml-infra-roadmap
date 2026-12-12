package domain

import (
	"fmt"
	"strings"
	"time"
)

const (
	MinPriceTicket = 100
	MaxPriceTicket = 100_000_000
	LimitAge       = 16
)

type cart struct {
	Balance int64
	IDcart  string
	NameUs  string
}

type User struct {
	ID   string
	Name string
	Cart cart
}

type Payment string

const (
	OnlinePayment Payment = "online"
	CashPayment   Payment = "cash"
)

func (p Payment) IsValid() bool {
	switch p {
	case OnlinePayment, CashPayment:
		return true
	default:
		return false
	}
}

func (c cart) IsValid() bool {
	return strings.TrimSpace(c.IDcart) != "" &&
		strings.TrimSpace(c.NameUs) != "" &&
		c.Balance >= MinPriceTicket && c.Balance <= MaxPriceTicket

}
func (u User) IsValid() bool {
	return strings.TrimSpace(u.ID) != "" &&
		strings.TrimSpace(u.Name) != "" &&
		u.Cart.IsValid()
}

type TrainTicket struct {
	user           User
	idticket       string
	idempotencykey string
	trainNumber    string
	payment        Payment
	stationID      string
	carriageNumber string
	departureAt    time.Time
	isusedAt       time.Time
}

func NewTrainTicket(
	user User,
	idticket string,
	idempotencykey string,
	trainNumber string,
	payment Payment,
	stationID string,
	carriageNumber string,
	departureAt time.Time,
	isusedAt time.Time,
) (TrainTicket, error) {
	idticket = strings.TrimSpace(idticket)
	trainNumber = strings.TrimSpace(trainNumber)
	stationID = strings.TrimSpace(stationID)
	user.Cart.IDcart = strings.TrimSpace(user.Cart.IDcart)
	user.Cart.NameUs = strings.TrimSpace(user.Cart.NameUs)
	user.ID = strings.TrimSpace(user.ID)
	user.Name = strings.TrimSpace(user.Name)

	if idticket == "" || idempotencykey == "" || stationID == "" || trainNumber == "" || carriageNumber == "" {
		return TrainTicket{}, fmt.Errorf("%w: idticket or idempotencykey or stationID or trainNumber or carriageNumber not required", ErrInvalid)
	}
	if !user.IsValid() || !payment.IsValid() {
		return TrainTicket{}, fmt.Errorf("%w: user or payment not Isvalid", ErrInvalid)
	}
	if isusedAt.IsZero() || departureAt.IsZero() {
		return TrainTicket{}, fmt.Errorf("%w: isusedAt or departureAt IsZero", ErrInvalid)
	}

	return TrainTicket{
		user:           user,
		idticket:       idticket,
		idempotencykey: idempotencykey,
		trainNumber:    trainNumber,
		payment:        payment,
		stationID:      stationID,
		carriageNumber: carriageNumber,
		departureAt:    departureAt.UTC(),
		isusedAt:       isusedAt.UTC(),
	}, nil
}

func (t TrainTicket) User() User             { return t.user }
func (t TrainTicket) Idticket() string       { return t.idticket }
func (t TrainTicket) Idempotencykey() string { return t.idempotencykey }
func (t TrainTicket) TrainNumber() string    { return t.trainNumber }
func (t TrainTicket) Payment() Payment       { return t.payment }
func (t TrainTicket) StationID() string      { return t.stationID }
func (t TrainTicket) CarriageNumber() string { return t.carriageNumber }
func (t TrainTicket) DepartureAt() time.Time { return t.departureAt }
func (t TrainTicket) IsusedAt() time.Time    { return t.isusedAt }
