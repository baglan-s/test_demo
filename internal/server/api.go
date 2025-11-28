package server

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.com/baglan-s/test-demo/internal/config"
)

type ApiServer struct {
	Config *config.Config
}

func NewApiServer(config *config.Config) *ApiServer {
	return &ApiServer{
		Config: config,
	}
}

func (s *ApiServer) Run() {
	router := InitRoutes(mux.NewRouter(), s)

	fmt.Println("Server is running and available on port: ", s.Config.ServerPort)
	http.ListenAndServe(fmt.Sprintf(":%s", s.Config.ServerPort), router)
}
