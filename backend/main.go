package main

import (
	"github.com/emilia-green/kanban-fullstack-project/internal/api/server"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
)

func main() {
	conn := &db.Connection{}
	conn.New()
	defer conn.Close()
	server.Run(conn)

}
