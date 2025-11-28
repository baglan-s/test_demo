package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"gitlab.com/baglan-s/test-demo/internal/services"
)

type StudentHandler struct {
	Service *services.StudentService
}

func NewStudentHandler(service *services.StudentService) *StudentHandler {
	return &StudentHandler{Service: service}
}

func (h *StudentHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	idParam := mux.Vars(r)["id"]
	if idParam == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "error while convertimg id param", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	pdf, err := h.Service.GetReport(ctx, id)
	if err != nil {
		http.Error(w, "failed to generate pdf: "+err.Error(), http.StatusBadGateway)
		return
	}

	filename := fmt.Sprintf("student_%s.pdf", id)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdf)
}
