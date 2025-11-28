package server

import (
	"github.com/gorilla/mux"

	"gitlab.com/baglan-s/test-demo/internal/handlers"
	"gitlab.com/baglan-s/test-demo/internal/services"
)

// Инициализирует все роуты для API сервера
func InitRoutes(router *mux.Router, server *ApiServer) *mux.Router {
	api := router.PathPrefix("/api/v1").Subrouter()

	initHealthRoutes(api, server)
	initStudentRoutes(api, server)

	return router
}

// Инициализирует роуты для проверки сервера
func initHealthRoutes(router *mux.Router, server *ApiServer) {
	service := services.NewHealthService()
	handler := handlers.NewHealthHandler(service)

	router.HandleFunc("/health", handler.Ping).Methods("GET")
}

func initStudentRoutes(router *mux.Router, server *ApiServer) {
	service := services.NewStudentService(server.Config)
	handler := handlers.NewStudentHandler(service)

	router.HandleFunc("/students/{id}/report", handler.GetReport).Methods("GET")
}
