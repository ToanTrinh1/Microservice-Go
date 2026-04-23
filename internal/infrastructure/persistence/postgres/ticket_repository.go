package postgres

import (
	"context"
	"time"

	"github.com/gunk2/go-base/internal/database"
	"github.com/gunk2/go-base/internal/domain/ticket"
)

// TicketRepository implements ticket.Repository
type TicketRepository struct {
	queries *database.Queries
}

// NewTicketRepository creates a new ticket repository
func NewTicketRepository(queries *database.Queries) *TicketRepository {
	return &TicketRepository{
		queries: queries,
	}
}

// queriesFromContext returns queries bound to the current transaction if one exists
func (r *TicketRepository) queriesFromContext(ctx context.Context) *database.Queries {
	if tx, ok := TxFromContext(ctx); ok {
		return r.queries.WithTx(tx)
	}
	return r.queries
}

// FindByID retrieves a ticket item by ID
func (r *TicketRepository) FindByID(ctx context.Context, id ticket.TicketID) (*ticket.TicketItem, error) {
	q := r.queriesFromContext(ctx)
	row, err := q.GetTicketItemById(ctx, id.Value())
	if err != nil {
		return nil, ticket.ErrTicketNotFound
	}

	return r.mapToTicketItem(row)
}

// Save persists a ticket item
func (r *TicketRepository) Save(ctx context.Context, item *ticket.TicketItem) error {
	return r.UpdateStock(ctx, item.ID(), item.Stock())
}

// UpdateStock updates only the stock information
func (r *TicketRepository) UpdateStock(ctx context.Context, id ticket.TicketID, stock ticket.Stock) error {
	q := r.queriesFromContext(ctx)
	params := database.UpdateTicketItemStockParams{
		ID:             id.Value(),
		StockAvailable: int32(stock.Available()),
	}
	return q.UpdateTicketItemStock(ctx, params)
}

func (r *TicketRepository) mapToTicketItem(row database.PreGoTicketItem) (*ticket.TicketItem, error) {
	id, err := ticket.NewTicketID(row.ID)
	if err != nil {
		return nil, err
	}

	stock, err := ticket.NewStock(
		int(row.StockInitial),
		int(row.StockAvailable),
		row.IsStockPrepared,
	)
	if err != nil {
		return nil, err
	}

	price, err := ticket.NewPrice(row.PriceOriginal, row.PriceFlash)
	if err != nil {
		return nil, err
	}

	endTime := time.Time{}
	if row.SaleEndTime.Valid {
		endTime = row.SaleEndTime.Time
	}

	salePeriod, err := ticket.NewSalePeriod(row.SaleStartTime, endTime)
	if err != nil {
		return nil, err
	}

	description := ""
	if row.Description.Valid {
		description = row.Description.String
	}

	createdAt := time.Now()
	if row.CreatedAt.Valid {
		createdAt = row.CreatedAt.Time
	}

	updatedAt := time.Now()
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time
	}

	return ticket.Reconstitute(
		id,
		row.Name,
		description,
		stock,
		price,
		salePeriod,
		ticket.TicketStatus(row.Status),
		row.ActivityID,
		createdAt,
		updatedAt,
	), nil
}
