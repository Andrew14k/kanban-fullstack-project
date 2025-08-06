package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
)

func Run(conn *db.Connection) {
	server := http.Server{
		Addr:         fmt.Sprintf(":%s", os.Getenv("PORT")),
		Handler:      Router(conn),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	defer server.Close()
	log.Printf("Server starting - localhost%v\n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
	
}
