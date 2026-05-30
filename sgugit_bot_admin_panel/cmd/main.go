package main

import (
	"fmt"
	"log"
	"net/http"

	botdb "github.com/kasariks/sgugit_bot_admin_panel/internal/bot_db"
	"github.com/kasariks/sgugit_bot_admin_panel/internal/server"
)

func main() {
	fmt.Println("Starting...")
	if err := botdb.Init(); err != nil {
		log.Fatal("Error with initing bot's database: ", err.Error())
	}

	router := server.CreateServer(&log.Logger{})

	if err := http.ListenAndServe(router.Server.Addr, router.Server.Handler); err != nil {
		log.Fatalf("Error with starting the server: %s", err.Error())
	}
	fmt.Println("Server has started")
}
