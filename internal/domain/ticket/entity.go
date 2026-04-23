package ticket

import (
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
)

// TicketItem is the aggregate root for ticket domain
type TicketItem struct {
	shared.AggregateRoot

	id          TicketID
	name        string
	description string
	stock       Stock
	price       Price
	salePeriod  SalePeriod
	status      TicketStatus
	activityID  int64
	createdAt   time.Time
	updatedAt   time.Time
}

// NewTicketItem creates a new ticket item
func NewTicketItem(
	id TicketID,
	name string,
	description string,
	stock Stock,
	price Price,
	salePeriod SalePeriod,
	activityID int64,
) *TicketItem {
	now := time.Now().UTC()
	t := &TicketItem{
		id:          id,
		name:        name,
		description: description,
		stock:       stock,
		price:       price,
		salePeriod:  salePeriod,
		status:      TicketStatusActive,
		activityID:  activityID,
		createdAt:   now,
		updatedAt:   now,
	}

	t.AddEvent(NewTicketCreatedEvent(id.Value(), name, stock.Initial(), price.Flash()))

	return t
}

// Reconstitute creates a ticket item from persisted data
func Reconstitute(
	id TicketID,
	name string,
	description string,
	stock Stock,
	price Price,
	salePeriod SalePeriod,
	status TicketStatus,
	activityID int64,
	createdAt time.Time,
	updatedAt time.Time,
) *TicketItem {
	return &TicketItem{
		id:          id,
		name:        name,
		description: description,
		stock:       stock,
		price:       price,
		salePeriod:  salePeriod,
		status:      status,
		activityID:  activityID,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// Getters
func (t *TicketItem) ID() TicketID           { return t.id }
func (t *TicketItem) Name() string           { return t.name }
func (t *TicketItem) Description() string    { return t.description }
func (t *TicketItem) Stock() Stock           { return t.stock }
func (t *TicketItem) Price() Price           { return t.price }
func (t *TicketItem) SalePeriod() SalePeriod { return t.salePeriod }
func (t *TicketItem) Status() TicketStatus   { return t.status }
func (t *TicketItem) ActivityID() int64      { return t.activityID }
func (t *TicketItem) CreatedAt() time.Time   { return t.createdAt }
func (t *TicketItem) UpdatedAt() time.Time   { return t.updatedAt }

// Business Methods

// CanPurchase checks if the ticket can be purchased
func (t *TicketItem) CanPurchase() error {
	if !t.status.IsActive() {
		return ErrTicketNotFound
	}
	if !t.salePeriod.HasStarted() {
		return ErrSaleNotStarted
	}
	if t.salePeriod.HasEnded() {
		return ErrSaleEnded
	}
	if !t.stock.HasStock() {
		return ErrInsufficientStock
	}
	return nil
}

// Reserve reserves stock for purchase
func (t *TicketItem) Reserve(quantity int) error {
	return t.ReserveWithContext(quantity, 0, "")
}

// ReserveWithContext reserves stock with user and order context (emits domain event)
func (t *TicketItem) ReserveWithContext(quantity int, userID int64, orderID string) error {
	if err := t.CanPurchase(); err != nil {
		return err
	}

	newStock, err := t.stock.Reserve(quantity)
	if err != nil {
		return err
	}

	t.stock = newStock
	t.updatedAt = time.Now().UTC()

	// Emit TicketReserved event
	t.AddEvent(NewTicketReservedEvent(
		t.id.Value(),
		quantity,
		t.stock.Available(),
		userID,
		orderID,
	))

	// Check if sold out
	if !t.stock.HasStock() {
		t.status = TicketStatusSoldOut
		// Emit TicketSoldOut event
		t.AddEvent(NewTicketSoldOutEvent(t.id.Value(), t.stock.Initial()))
	}

	return nil
}

// Release releases reserved stock (emits domain event)
func (t *TicketItem) Release(quantity int) {
	t.ReleaseWithReason(quantity, "")
}

// ReleaseWithReason releases reserved stock with a reason (emits domain event)
func (t *TicketItem) ReleaseWithReason(quantity int, reason string) {
	t.stock = t.stock.Release(quantity)
	t.updatedAt = time.Now().UTC()

	// Emit TicketReleased event
	t.AddEvent(NewTicketReleasedEvent(
		t.id.Value(),
		quantity,
		t.stock.Available(),
		reason,
	))

	// If was sold out, reactivate
	if t.status.IsSoldOut() && t.stock.HasStock() {
		t.status = TicketStatusActive
	}
}

// CurrentPrice returns the current price
func (t *TicketItem) CurrentPrice() int64 {
	isFlashSale := t.salePeriod.IsActive() && t.price.HasFlashPrice()
	return t.price.CurrentPrice(isFlashSale)
}

// IsFlashSaleActive checks if flash sale is active
func (t *TicketItem) IsFlashSaleActive() bool {
	return t.salePeriod.IsActive() && t.price.HasFlashPrice()
}

// Activate activates the ticket item
func (t *TicketItem) Activate() {
	if t.stock.HasStock() {
		t.status = TicketStatusActive
	} else {
		t.status = TicketStatusSoldOut
	}
	t.updatedAt = time.Now().UTC()
	t.AddEvent(NewTicketUpdatedEvent(t.id.Value(), "activated"))
}

// Deactivate deactivates the ticket item
func (t *TicketItem) Deactivate() {
	t.status = TicketStatusInactive
	t.updatedAt = time.Now().UTC()
	t.AddEvent(NewTicketUpdatedEvent(t.id.Value(), "deactivated"))
}

// UpdateStock updates the stock information
func (t *TicketItem) UpdateStock(stock Stock) {
	t.stock = stock
	if !t.stock.HasStock() {
		t.status = TicketStatusSoldOut
	} else if t.status.IsSoldOut() {
		t.status = TicketStatusActive
	}
	t.updatedAt = time.Now().UTC()
	t.AddEvent(NewTicketUpdatedEvent(t.id.Value(), "stock_updated"))
}

// UpdatePrice updates the pricing
func (t *TicketItem) UpdatePrice(price Price) {
	t.price = price
	t.updatedAt = time.Now().UTC()
	t.AddEvent(NewTicketUpdatedEvent(t.id.Value(), "price_updated"))
}

// UpdateSalePeriod updates the sale period
func (t *TicketItem) UpdateSalePeriod(salePeriod SalePeriod) {
	t.salePeriod = salePeriod
	t.updatedAt = time.Now().UTC()
	t.AddEvent(NewTicketUpdatedEvent(t.id.Value(), "sale_period_updated"))
}
