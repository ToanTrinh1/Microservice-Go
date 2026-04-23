package ticket

import (
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
)

// TicketID value object
type TicketID struct {
	value int64
}

func NewTicketID(value int64) (TicketID, error) {
	if value <= 0 {
		return TicketID{}, shared.ErrInvalidArgument
	}
	return TicketID{value: value}, nil
}

func (id TicketID) Value() int64  { return id.value }
func (id TicketID) Int64() int64  { return id.value }
func (id TicketID) IsEmpty() bool { return id.value == 0 }

func (id TicketID) Equals(other TicketID) bool {
	return id.value == other.value
}

// Stock value object - handles stock quantities
type Stock struct {
	initial   int
	available int
	prepared  bool
}

func NewStock(initial, available int, prepared bool) (Stock, error) {
	if initial < 0 || available < 0 {
		return Stock{}, shared.ErrInvalidArgument
	}
	if available > initial {
		return Stock{}, shared.ErrInvalidArgument
	}
	return Stock{
		initial:   initial,
		available: available,
		prepared:  prepared,
	}, nil
}

func (s Stock) Initial() int    { return s.initial }
func (s Stock) Available() int  { return s.available }
func (s Stock) IsPrepared() bool { return s.prepared }

// HasStock checks if there's available stock
func (s Stock) HasStock() bool {
	return s.available > 0
}

// CanReserve checks if quantity can be reserved
func (s Stock) CanReserve(quantity int) bool {
	return s.available >= quantity && s.prepared
}

// Reserve reduces available stock
func (s Stock) Reserve(quantity int) (Stock, error) {
	if !s.CanReserve(quantity) {
		return Stock{}, ErrInsufficientStock
	}
	return Stock{
		initial:   s.initial,
		available: s.available - quantity,
		prepared:  s.prepared,
	}, nil
}

// Release adds back to available stock
func (s Stock) Release(quantity int) Stock {
	newAvailable := s.available + quantity
	if newAvailable > s.initial {
		newAvailable = s.initial
	}
	return Stock{
		initial:   s.initial,
		available: newAvailable,
		prepared:  s.prepared,
	}
}

// SoldPercentage returns the percentage of sold stock
func (s Stock) SoldPercentage() float64 {
	if s.initial == 0 {
		return 0
	}
	sold := s.initial - s.available
	return float64(sold) / float64(s.initial) * 100
}

// Price value object - handles pricing
type Price struct {
	original int64
	flash    int64
}

func NewPrice(original, flash int64) (Price, error) {
	if original < 0 || flash < 0 {
		return Price{}, ErrInvalidPrice
	}
	return Price{
		original: original,
		flash:    flash,
	}, nil
}

func (p Price) Original() int64 { return p.original }
func (p Price) Flash() int64    { return p.flash }

// CurrentPrice returns the current applicable price
func (p Price) CurrentPrice(isFlashSale bool) int64 {
	if isFlashSale && p.flash > 0 {
		return p.flash
	}
	return p.original
}

// DiscountPercentage calculates discount percentage
func (p Price) DiscountPercentage() float64 {
	if p.original == 0 || p.flash == 0 {
		return 0
	}
	if p.flash >= p.original {
		return 0
	}
	return float64(p.original-p.flash) / float64(p.original) * 100
}

// HasFlashPrice checks if there's a flash price
func (p Price) HasFlashPrice() bool {
	return p.flash > 0 && p.flash < p.original
}

// SalePeriod value object - handles sale time windows
type SalePeriod struct {
	startTime time.Time
	endTime   time.Time
}

func NewSalePeriod(startTime, endTime time.Time) (SalePeriod, error) {
	if !startTime.IsZero() && !endTime.IsZero() && endTime.Before(startTime) {
		return SalePeriod{}, shared.ErrInvalidArgument
	}
	return SalePeriod{
		startTime: startTime,
		endTime:   endTime,
	}, nil
}

func (s SalePeriod) StartTime() time.Time { return s.startTime }
func (s SalePeriod) EndTime() time.Time   { return s.endTime }

// IsActive checks if the sale is currently active
func (s SalePeriod) IsActive() bool {
	if s.startTime.IsZero() && s.endTime.IsZero() {
		return true // No period defined means always active
	}
	now := time.Now().UTC()
	if !s.startTime.IsZero() && now.Before(s.startTime) {
		return false
	}
	if !s.endTime.IsZero() && now.After(s.endTime) {
		return false
	}
	return true
}

// HasStarted checks if the sale has started
func (s SalePeriod) HasStarted() bool {
	if s.startTime.IsZero() {
		return true
	}
	return time.Now().UTC().After(s.startTime)
}

// HasEnded checks if the sale has ended
func (s SalePeriod) HasEnded() bool {
	if s.endTime.IsZero() {
		return false
	}
	return time.Now().UTC().After(s.endTime)
}

// RemainingTime returns time remaining until sale ends
func (s SalePeriod) RemainingTime() time.Duration {
	if s.endTime.IsZero() {
		return 0
	}
	remaining := time.Until(s.endTime)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// TicketStatus represents ticket item status
type TicketStatus int

const (
	TicketStatusInactive TicketStatus = 0
	TicketStatusActive   TicketStatus = 1
	TicketStatusSoldOut  TicketStatus = 2
)

func (s TicketStatus) String() string {
	switch s {
	case TicketStatusInactive:
		return "inactive"
	case TicketStatusActive:
		return "active"
	case TicketStatusSoldOut:
		return "sold_out"
	default:
		return "unknown"
	}
}

func (s TicketStatus) IsActive() bool {
	return s == TicketStatusActive
}

func (s TicketStatus) IsSoldOut() bool {
	return s == TicketStatusSoldOut
}
