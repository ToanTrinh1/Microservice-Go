package ticket

import "errors"

// Ticket domain errors - Business rule violations
var (
	ErrTicketNotFound     = errors.New("ticket item not found")
	ErrTicketNotAvailable = errors.New("ticket is not available")
	ErrTicketSoldOut      = errors.New("ticket is sold out")
	ErrInsufficientStock  = errors.New("insufficient stock available")
	ErrSaleNotStarted     = errors.New("flash sale has not started")
	ErrSaleEnded          = errors.New("flash sale has ended")
	ErrInvalidPrice       = errors.New("invalid price")
)
