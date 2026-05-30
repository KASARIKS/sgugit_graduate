package server

import (
	"log"
	"net/http"
	"time"

	"github.com/kasariks/sgugit_bot_admin_panel/internal/db"
	"github.com/kasariks/sgugit_bot_admin_panel/internal/handlers"
)

const serverPort = ":80"

type routerData struct {
	Logger *log.Logger
	Server *http.Server
}

func CreateServer(logger *log.Logger) *routerData {
	db.Init()
	handlers.Init()
	routerData := newRouterData(logger)
	return routerData
}

func newRouterData(logger *log.Logger) *routerData {
	server := &http.Server{
		Addr:         serverPort,
		Handler:      http.DefaultServeMux,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 5,
	}

	router := &routerData{
		Logger: logger,
		Server: server,
	}

	return router
}
