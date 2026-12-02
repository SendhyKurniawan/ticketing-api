package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/SendhyKurniawan/ticketing-api/internal/service"
)

func TestGetTicketRejectsInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// The service is never reached for an invalid id, so it needs no repository.
	NewTicketHandler(service.NewTicketService(nil)).Register(r)

	for _, id := range []string{"abc", "0", "-1"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/tickets/"+id, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("GET /tickets/%s = %d, want 400", id, w.Code)
		}
	}
}
