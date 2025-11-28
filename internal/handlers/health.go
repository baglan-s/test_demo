package handlers

import (
	"net/http"

	"gitlab.com/baglan-s/test-demo/internal/dto"
	"gitlab.com/baglan-s/test-demo/internal/services"
	"gitlab.com/baglan-s/test-demo/internal/utils"
)

type HealthHandler struct {
	Service *services.HealthService
}

// Инициализирует новый handler для проверки здоровья сервера
func NewHealthHandler(service *services.HealthService) *HealthHandler {
	return &HealthHandler{
		Service: service,
	}
}

func (h *HealthHandler) Ping(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, dto.HealthResponse{
		Status: h.Service.Check(),
	})
}
