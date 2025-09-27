package api

import (
	"context"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
)

var globalHTTPServer *http.Server

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/miner-types/{minerClass}").Methods("GET").HandlerFunc(s.httpHandlers.GetMinerInfoHandler)
	router.Path("/miner-types").Methods("GET").HandlerFunc(s.httpHandlers.GetMinersInfoHandler)
	router.Path("/miner").Methods("POST").HandlerFunc(s.httpHandlers.NewMinerHandler)
	router.Path("/miner").Methods("GET").HandlerFunc(s.httpHandlers.GetAllMinersHandler)
	router.Path("/enterprise").Methods("GET").HandlerFunc(s.httpHandlers.GetEnterpriseInfoHandler)
	router.Path("/enterprise/end").Methods("POST").HandlerFunc(s.httpHandlers.EndGameHandler)
	router.Path("/gear-types/{gearClass}").Methods("GET").HandlerFunc(s.httpHandlers.GetGearInfoHandler)
	router.Path("/gear-types").Methods("GET").HandlerFunc(s.httpHandlers.GetAllGearInfoHandler)
	router.Path("/gear").Methods("POST").HandlerFunc(s.httpHandlers.BuyGearHandler)
	router.Path("/gear").Methods("GET").HandlerFunc(s.httpHandlers.GetAllGearHandler)

	globalHTTPServer = &http.Server{
		Addr:    "localhost:9091",
		Handler: router,
	}
	fmt.Println("HTTP сервер был запущен!")

	return globalHTTPServer.ListenAndServe()
}

func StopServer() {
	if globalHTTPServer != nil {
		globalHTTPServer.Shutdown(context.Background())
	}
}
