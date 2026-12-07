package domain

import (
	"strings"
	"time"
)

const (
	MinParkingAmount  = 5_000
	MaxParkingAmount  = 500_000
	MinParkingMinutes = 15
	MaxParkingMinutes = 1_440
)

type ParkingZone string

const (
	ParkingZoneCenter  ParkingZone = "center"
	ParkingZoneAirport ParkingZone = "airport"
	ParkingZoneSuburb  ParkingZone = "suburb"
)

func (z ParkingZone) IsValid() bool {
	switch z {
	case ParkingZoneCenter, ParkingZoneAirport, ParkingZoneSuburb:
		return true
	default:
		return false
	}
}

type VehicleInfo struct {
	DriverID    string
	PlateNumber string
}

func (v VehicleInfo) IsValid() bool {
	return strings.TrimSpace(v.DriverID) != "" &&
		strings.TrimSpace(v.PlateNumber) != ""
}

type ParkingPayment struct {
	id             string
	vehicle        VehicleInfo
	zone           ParkingZone
	idempotencyKey string
	minutes        int
	amount         int64
	paidAt         time.Time
}

func NewParkingPayment(id string,vehicle VehicleInfo,zone ParkingZone,idempotencyKey string,minutes int,amount int64,paidAt time.Time,) (ParkingPayment, error) {
	id = strings.TrimSpace(id)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	zone = ParkingZone(strings.ToLower(strings.TrimSpace(string(zone))))

	if id == "" || idempotencyKey == "" {
		return ParkingPayment{}, ErrInvalid
	}
	if !vehicle.IsValid() {
		return ParkingPayment{}, ErrInvalid
	}
	if !zone.IsValid() {
		return ParkingPayment{}, ErrInvalid
	}
	if minutes < MinParkingMinutes || minutes > MaxParkingMinutes {
		return ParkingPayment{}, ErrInvalid
	}
	if amount < MinParkingAmount || amount > MaxParkingAmount {
		return ParkingPayment{}, ErrInvalidMoney
	}
	if paidAt.IsZero() {
		return ParkingPayment{}, ErrInvalid
	}
return ParkingPayment{
	id:             id,
	vehicle:        vehicle,
	zone:           zone,
	idempotencyKey: idempotencyKey,
	minutes:        minutes,
	amount:         amount,
	paidAt:         paidAt.UTC(),
	}, nil
}

func (p ParkingPayment) ID() string             { return p.id }
func (p ParkingPayment) Vehicle() VehicleInfo   { return p.vehicle }
func (p ParkingPayment) Zone() ParkingZone      { return p.zone }
func (p ParkingPayment) IdempotencyKey() string { return p.idempotencyKey }
func (p ParkingPayment) Minutes() int           { return p.minutes }
func (p ParkingPayment) Amount() int64          { return p.amount }
func (p ParkingPayment) PaidAt() time.Time      { return p.paidAt }
