package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/SendhyKurniawan/ticketing-api/internal/apperror"
	"github.com/SendhyKurniawan/ticketing-api/internal/service"
)

type TicketHandler struct {
	svc *service.TicketService
}

func NewTicketHandler(svc *service.TicketService) *TicketHandler {
	return &TicketHandler{svc: svc}
}

func (h *TicketHandler) Register(r gin.IRouter) {
	g := r.Group("/tickets")
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.GET("", notImplemented)                // TCK-401: list + pagination + filters
	g.PATCH("/:id/status", notImplemented)   // TCK-402: status transitions
	g.PATCH("/:id/assignee", notImplemented) // TCK-403: assign to an agent
	g.DELETE("/:id", notImplemented)         // TCK-503: admin only
}

// create godoc
// @Summary  Create a ticket
// @Tags     tickets
// @Accept   json
// @Produce  json
// @Param    body  body      service.CreateTicketInput  true  "Ticket"
// @Success  201   {object}  map[string]model.Ticket
// @Failure  400   {object}  map[string]apperror.Error
// @Router   /tickets [post]
func (h *TicketHandler) create(c *gin.Context) {
	var in service.CreateTicketInput
	if err := c.ShouldBindJSON(&in); err != nil {
		// TCK-301: return per-field validation errors instead of the raw validator text
		apperror.Respond(c, apperror.BadRequest(err.Error()))
		return
	}
	t, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		apperror.Respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": t})
}

// get godoc
// @Summary  Get a ticket
// @Tags     tickets
// @Produce  json
// @Param    id   path      int  true  "Ticket ID"
// @Success  200  {object}  map[string]model.Ticket
// @Failure  400  {object}  map[string]apperror.Error
// @Failure  404  {object}  map[string]apperror.Error
// @Router   /tickets/{id} [get]
func (h *TicketHandler) get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		apperror.Respond(c, apperror.BadRequest("id must be a positive integer"))
		return
	}
	t, err := h.svc.Get(c.Request.Context(), uint(id))
	if err != nil {
		apperror.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": t})
}

func notImplemented(c *gin.Context) {
	apperror.Respond(c, apperror.ErrNotImplemented)
}
