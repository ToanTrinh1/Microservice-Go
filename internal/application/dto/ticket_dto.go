package dto

// TicketItemResponse represents a ticket item response
type TicketItemResponse struct {
	TicketItemID   int64  `json:"ticketItemId"`
	TicketItemName string `json:"ticketItemName"`
	StockAvailable int    `json:"stockAvailable"`
	StockInitial   int    `json:"stockInitial"`
}

// TicketItemDetailResponse represents detailed ticket item information
type TicketItemDetailResponse struct {
	TicketItemID   int64   `json:"ticketItemId"`
	TicketItemName string  `json:"ticketItemName"`
	Description    string  `json:"description"`
	StockAvailable int     `json:"stockAvailable"`
	StockInitial   int     `json:"stockInitial"`
	PriceOriginal  int64   `json:"priceOriginal"`
	PriceFlash     int64   `json:"priceFlash"`
	CurrentPrice   int64   `json:"currentPrice"`
	IsFlashSale    bool    `json:"isFlashSale"`
	Status         string  `json:"status"`
}

// TicketItemIDRequest represents a ticket item ID request (URI parameter)
type TicketItemIDRequest struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}
