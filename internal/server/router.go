package server

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/SendhyKurniawan/ticketing-api/internal/handler"
	"github.com/SendhyKurniawan/ticketing-api/internal/middleware"
	"github.com/SendhyKurniawan/ticketing-api/internal/repository"
	"github.com/SendhyKurniawan/ticketing-api/internal/service"
)

func NewRouter(log *slog.Logger, db *gorm.DB) *gin.Engine {
	r := gin.New()
	// TCK-302: replace gin.Recovery with a JSON recovery that logs the panic
	r.Use(middleware.RequestID(), middleware.Logger(log), gin.Recovery())

	r.GET("/healthz", handler.Health(db))

	v1 := r.Group("/api/v1")
	tickets := handler.NewTicketHandler(service.NewTicketService(repository.NewTicketRepository(db)))
	tickets.Register(v1)

	return r
}
