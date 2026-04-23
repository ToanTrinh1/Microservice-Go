package ticket

import (
	"context"
)

// Service provides domain operations for tickets
type Service struct {
	repo      Repository
	cacheRepo CacheRepository
}

// NewService creates a new ticket domain service
func NewService(repo Repository, cacheRepo CacheRepository) *Service {
	return &Service{
		repo:      repo,
		cacheRepo: cacheRepo,
	}
}

// GetByID retrieves a ticket item by ID with caching
func (s *Service) GetByID(ctx context.Context, id TicketID) (*TicketItem, error) {
	// Try cache first with distributed lock for cache stampede prevention
	if s.cacheRepo != nil {
		return s.cacheRepo.GetWithLock(ctx, id, func() (*TicketItem, error) {
			return s.repo.FindByID(ctx, id)
		})
	}

	// Fallback to direct database query
	return s.repo.FindByID(ctx, id)
}

// GetCachedJSON returns the cached pre-encoded JSON response if available
func (s *Service) GetCachedJSON(ctx context.Context, id TicketID) ([]byte, error) {
	if s.cacheRepo == nil {
		return nil, nil
	}
	return s.cacheRepo.GetPreEncodedJSON(ctx, id)
}

// GetByIDWithoutCache retrieves a ticket directly from database
func (s *Service) GetByIDWithoutCache(ctx context.Context, id TicketID) (*TicketItem, error) {
	return s.repo.FindByID(ctx, id)
}

// Reserve reserves stock for a ticket
func (s *Service) Reserve(ctx context.Context, id TicketID, quantity int) error {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ErrTicketNotFound
	}

	if err := item.Reserve(quantity); err != nil {
		return err
	}

	if err := s.repo.UpdateStock(ctx, id, item.Stock()); err != nil {
		return err
	}

	// Invalidate cache
	if s.cacheRepo != nil {
		_ = s.cacheRepo.Delete(ctx, id)
	}

	return nil
}

// Release releases reserved stock
func (s *Service) Release(ctx context.Context, id TicketID, quantity int) error {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ErrTicketNotFound
	}

	item.Release(quantity)

	if err := s.repo.UpdateStock(ctx, id, item.Stock()); err != nil {
		return err
	}

	// Invalidate cache
	if s.cacheRepo != nil {
		_ = s.cacheRepo.Delete(ctx, id)
	}

	return nil
}

// InvalidateCache invalidates the cache for a ticket
func (s *Service) InvalidateCache(ctx context.Context, id TicketID) error {
	if s.cacheRepo != nil {
		return s.cacheRepo.Delete(ctx, id)
	}
	return nil
}
