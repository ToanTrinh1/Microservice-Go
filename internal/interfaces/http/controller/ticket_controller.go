package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/application/dto"
	ticketquery "github.com/gunk2/go-base/internal/application/query/ticket"
	"github.com/gunk2/go-base/pkg/response"
)

// keep DTO referenced for swagger generation
var _ dto.TicketItemResponse

// TicketController handles ticket HTTP requests
type TicketController struct {
	getTicketQuery       *ticketquery.GetTicketItemQuery
	getTicketDetailQuery *ticketquery.GetTicketItemDetailQuery
}

// NewTicketController creates a new ticket controller
func NewTicketController(
	getTicketQuery *ticketquery.GetTicketItemQuery,
	getTicketDetailQuery *ticketquery.GetTicketItemDetailQuery,
) *TicketController {
	return &TicketController{
		getTicketQuery:       getTicketQuery,
		getTicketDetailQuery: getTicketDetailQuery,
	}
}

// GetTicket gets a ticket item by ID
// @Summary Get ticket by ID
// @Description Get a ticket item's details by ID
// @Tags Ticket
// @Accept json
// @Produce json
// @Param id path int true "Ticket ID"
// @Success 200 {object} response.ResponseData{data=dto.TicketItemResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Router /tickets/{id} [get]
func (c *TicketController) GetTicket(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid ticket ID")
		return
	}

	// Fast path: serve pre-encoded JSON from cache if present
	if cachedJSON, err := c.getTicketQuery.GetCachedJSON(ctx.Request.Context(), id); err == nil && len(cachedJSON) > 0 {
		ctx.Data(http.StatusOK, "application/json", cachedJSON)
		return
	}

	result, err := c.getTicketQuery.Execute(ctx.Request.Context(), id)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetTicketDetail gets detailed ticket information by ID
// @Summary Get ticket detail by ID
// @Description Get detailed ticket information including price and sale period
// @Tags Ticket
// @Accept json
// @Produce json
// @Param id path int true "Ticket ID"
// @Success 200 {object} response.ResponseData{data=dto.TicketItemDetailResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Router /tickets/{id}/detail [get]
func (c *TicketController) GetTicketDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.ErrorResponse(ctx, http.StatusBadRequest, "Invalid ticket ID")
		return
	}

	result, err := c.getTicketDetailQuery.Execute(ctx.Request.Context(), id)
	if err != nil {
		response.HandleDomainError(ctx, err)
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}
