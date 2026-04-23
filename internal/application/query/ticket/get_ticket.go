package ticket

import (
	"context"

	"github.com/gunk2/go-base/internal/application/dto"
	"github.com/gunk2/go-base/internal/domain/ticket"
)

// GetTicketItemQuery handles getting ticket item by ID
type GetTicketItemQuery struct {
	ticketService *ticket.Service
}

// NewGetTicketItemQuery creates a new get ticket item query handler
func NewGetTicketItemQuery(ticketService *ticket.Service) *GetTicketItemQuery {
	return &GetTicketItemQuery{
		ticketService: ticketService,
	}
}

// Execute handles the get ticket item request
func (q *GetTicketItemQuery) Execute(ctx context.Context, ticketID int64) (*dto.TicketItemResponse, error) {
	id, err := ticket.NewTicketID(ticketID)
	if err != nil {
		return nil, err
	}

	item, err := q.ticketService.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.TicketItemResponse{
		TicketItemID:   item.ID().Value(),
		TicketItemName: item.Name(),
		StockAvailable: item.Stock().Available(),
		StockInitial:   item.Stock().Initial(),
	}, nil
}

// GetCachedJSON returns the pre-encoded JSON response if it is already cached
// This avoids JSON marshalling on the hot path when the cache is warm.
func (q *GetTicketItemQuery) GetCachedJSON(ctx context.Context, ticketID int64) ([]byte, error) {
	id, err := ticket.NewTicketID(ticketID)
	if err != nil {
		return nil, err
	}
	return q.ticketService.GetCachedJSON(ctx, id)
}

// GetTicketItemDetailQuery handles getting detailed ticket item info
type GetTicketItemDetailQuery struct {
	ticketService *ticket.Service
}

// NewGetTicketItemDetailQuery creates a new get ticket item detail query handler
func NewGetTicketItemDetailQuery(ticketService *ticket.Service) *GetTicketItemDetailQuery {
	return &GetTicketItemDetailQuery{
		ticketService: ticketService,
	}
}

// Execute handles the get ticket item detail request
func (q *GetTicketItemDetailQuery) Execute(ctx context.Context, ticketID int64) (*dto.TicketItemDetailResponse, error) {
	id, err := ticket.NewTicketID(ticketID)
	if err != nil {
		return nil, err
	}

	item, err := q.ticketService.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.TicketItemDetailResponse{
		TicketItemID:   item.ID().Value(),
		TicketItemName: item.Name(),
		Description:    item.Description(),
		StockAvailable: item.Stock().Available(),
		StockInitial:   item.Stock().Initial(),
		PriceOriginal:  item.Price().Original(),
		PriceFlash:     item.Price().Flash(),
		CurrentPrice:   item.CurrentPrice(),
		IsFlashSale:    item.IsFlashSaleActive(),
		Status:         item.Status().String(),
	}, nil
}
