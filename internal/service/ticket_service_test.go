package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SendhyKurniawan/ticketing-api/internal/model"
)

type fakeTicketRepo struct {
	err error
}

func (f *fakeTicketRepo) Create(_ context.Context, t *model.Ticket) error {
	if f.err != nil {
		return f.err
	}
	t.ID = 1
	return nil
}

func (f *fakeTicketRepo) FindByID(context.Context, uint) (*model.Ticket, error) {
	return nil, f.err
}

func TestCreateTicket(t *testing.T) {
	tests := []struct {
		name         string
		in           CreateTicketInput
		repoErr      error
		wantTitle    string
		wantPriority model.Priority
		wantErr      bool
	}{
		{
			name:         "trims title and defaults priority to medium",
			in:           CreateTicketInput{Title: "  Printer broken  ", ReporterID: 1},
			wantTitle:    "Printer broken",
			wantPriority: model.PriorityMedium,
		},
		{
			name:         "keeps the given priority",
			in:           CreateTicketInput{Title: "Server down", Priority: model.PriorityHigh, ReporterID: 1},
			wantTitle:    "Server down",
			wantPriority: model.PriorityHigh,
		},
		{
			name:    "returns the repository error",
			in:      CreateTicketInput{Title: "Server down", ReporterID: 1},
			repoErr: errors.New("db down"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTicketService(&fakeTicketRepo{err: tt.repoErr}).Create(context.Background(), tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Status != model.StatusOpen {
				t.Errorf("status = %q, want %q", got.Status, model.StatusOpen)
			}
			if got.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", got.Title, tt.wantTitle)
			}
			if got.Priority != tt.wantPriority {
				t.Errorf("priority = %q, want %q", got.Priority, tt.wantPriority)
			}
		})
	}
}
