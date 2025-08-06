package handlers

import (
	"fmt"
	"net/http"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/emilia-green/kanban-fullstack-project/internal/queries"
	"github.com/go-chi/chi/v5"
)

func (conn *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "username")

	if len(name) < 1 {
		utils.BadRequest(w, fmt.Errorf("username not found"))
		return

	}

	user, err := queries.GetUserByName(conn.Conn, name)
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, user)
}
