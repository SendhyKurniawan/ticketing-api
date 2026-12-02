package service

import (
	"context"
	"strings"

	"github.com/SendhyKurniawan/ticketing-api/internal/model"
)

// TicketRepository is declared here, where it is used, so tests can pass a fake.
type TicketRepository interface {
	Create(ctx context.Context, t *model.Ticket) error
	FindByID(ctx context.Context, id uint) (*model.Ticket, error)
}

type CreateTicketInput struct {
	Title       string         `json:"title" binding:"required,min=5,max=200"`
	Description string         `json:"description" binding:"max=5000"`
	Priority    model.Priority `json:"priority" binding:"omitempty,oneof=low medium high"`
	// TODO(TCK-502): take the reporter from the JWT claims, not the request body.
	ReporterID uint `json:"reporter_id" binding:"required"`
}

type TicketService struct {
	repo TicketRepository
}

func NewTicketService(repo TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) Create(ctx context.Context, in CreateTicketInput) (*model.Ticket, error) {
	t := &model.Ticket{
		Title:       strings.TrimSpace(in.Title),
		Description: in.Description,
		Status:      model.StatusOpen,
		Priority:    in.Priority,
		ReporterID:  in.ReporterID,
	}
	if t.Priority == "" {
		t.Priority = model.PriorityMedium
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *TicketService) Get(ctx context.Context, id uint) (*model.Ticket, error) {
	return s.repo.FindByID(ctx, id)
}
