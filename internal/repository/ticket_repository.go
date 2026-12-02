package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/SendhyKurniawan/ticketing-api/internal/apperror"
	"github.com/SendhyKurniawan/ticketing-api/internal/model"
)

type TicketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) Create(ctx context.Context, t *model.Ticket) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TicketRepository) FindByID(ctx context.Context, id uint) (*model.Ticket, error) {
	var t model.Ticket
	err := r.db.WithContext(ctx).First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}
