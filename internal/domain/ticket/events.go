package ticket

import (
	"fmt"
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
)

const (
	AggregateTypeTicket = "ticket"

	// Event types
	EventTypeTicketCreated  = "ticket.created"
	EventTypeTicketReserved = "ticket.reserved"
	EventTypeTicketReleased = "ticket.released"
	EventTypeTicketSoldOut  = "ticket.sold_out"
	EventTypeTicketUpdated  = "ticket.updated"
)

// TicketCreatedEventData is the payload for TicketCreatedEvent
type TicketCreatedEventData struct {
	TicketID     int64  `json:"ticket_id"`
	Name         string `json:"name"`
	StockInitial int    `json:"stock_initial"`
	PriceFlash   int64  `json:"price_flash"`
}

// NewTicketCreatedEvent creates a new TicketCreatedEvent
func NewTicketCreatedEvent(ticketID int64, name string, stockInitial int, priceFlash int64) shared.DomainEvent {
	return shared.NewBaseEvent(
		EventTypeTicketCreated,
		fmt.Sprintf("%d", ticketID),
		AggregateTypeTicket,
		TicketCreatedEventData{
			TicketID:     ticketID,
			Name:         name,
			StockInitial: stockInitial,
			PriceFlash:   priceFlash,
		},
	)
}

// TicketReservedEventData is the payload for TicketReservedEvent
type TicketReservedEventData struct {
	TicketID       int64     `json:"ticket_id"`
	Quantity       int       `json:"quantity"`
	StockRemaining int       `json:"stock_remaining"`
	ReservedAt     time.Time `json:"reserved_at"`
	UserID         int64     `json:"user_id,omitempty"`
	OrderID        string    `json:"order_id,omitempty"`
}

// NewTicketReservedEvent creates a new TicketReservedEvent
func NewTicketReservedEvent(ticketID int64, quantity, stockRemaining int, userID int64, orderID string) shared.DomainEvent {
	return shared.NewBaseEvent(
		EventTypeTicketReserved,
		fmt.Sprintf("%d", ticketID),
		AggregateTypeTicket,
		TicketReservedEventData{
			TicketID:       ticketID,
			Quantity:       quantity,
			StockRemaining: stockRemaining,
			ReservedAt:     time.Now().UTC(),
			UserID:         userID,
			OrderID:        orderID,
		},
	)
}

// TicketReleasedEventData is the payload for TicketReleasedEvent
type TicketReleasedEventData struct {
	TicketID       int64     `json:"ticket_id"`
	Quantity       int       `json:"quantity"`
	StockRemaining int       `json:"stock_remaining"`
	ReleasedAt     time.Time `json:"released_at"`
	Reason         string    `json:"reason,omitempty"`
}

// NewTicketReleasedEvent creates a new TicketReleasedEvent
func NewTicketReleasedEvent(ticketID int64, quantity, stockRemaining int, reason string) shared.DomainEvent {
	return shared.NewBaseEvent(
		EventTypeTicketReleased,
		fmt.Sprintf("%d", ticketID),
		AggregateTypeTicket,
		TicketReleasedEventData{
			TicketID:       ticketID,
			Quantity:       quantity,
			StockRemaining: stockRemaining,
			ReleasedAt:     time.Now().UTC(),
			Reason:         reason,
		},
	)
}

// TicketUpdatedEventData is the payload for TicketUpdatedEvent
type TicketUpdatedEventData struct {
	TicketID  int64     `json:"ticket_id"`
	Action    string    `json:"action"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTicketUpdatedEvent creates a new TicketUpdatedEvent
func NewTicketUpdatedEvent(ticketID int64, action string) shared.DomainEvent {
	return shared.NewBaseEvent(
		EventTypeTicketUpdated,
		fmt.Sprintf("%d", ticketID),
		AggregateTypeTicket,
		TicketUpdatedEventData{
			TicketID:  ticketID,
			Action:    action,
			UpdatedAt: time.Now().UTC(),
		},
	)
}

// TicketSoldOutEventData is the payload for TicketSoldOutEvent
type TicketSoldOutEventData struct {
	TicketID  int64     `json:"ticket_id"`
	SoldOutAt time.Time `json:"sold_out_at"`
	TotalSold int       `json:"total_sold"`
}

// NewTicketSoldOutEvent creates a new TicketSoldOutEvent
func NewTicketSoldOutEvent(ticketID int64, totalSold int) shared.DomainEvent {
	return shared.NewBaseEvent(
		EventTypeTicketSoldOut,
		fmt.Sprintf("%d", ticketID),
		AggregateTypeTicket,
		TicketSoldOutEventData{
			TicketID:  ticketID,
			SoldOutAt: time.Now().UTC(),
			TotalSold: totalSold,
		},
	)
}
