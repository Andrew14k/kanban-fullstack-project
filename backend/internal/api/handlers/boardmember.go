package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/emilia-green/kanban-fullstack-project/internal/queries"
	"github.com/go-chi/chi/v5"
)

func GetBoardMemID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing board ID from path: %v", r.URL.Path)
	}
	return id, nil
}
func (conn *Handler) GetBoardMembers(w http.ResponseWriter, r *http.Request) {
	boardid, err := GetBoardMemID(r)
	boardmem, err := queries.GetBoardMembers(conn.Conn, boardid) // needs to be implemented
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, boardmem)
}
func (conn *Handler) AddBoardMember(w http.ResponseWriter, r *http.Request) {
	boardid, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	userName := chi.URLParam(r, "nameToAdd")

	newEntryID, err := queries.GetUserByName(conn.Conn, userName)
	if err != nil {
		utils.BadRequest(w, "user doesn't exist")
		return

	}

	boardmem, err := queries.AddBoardMember(conn.Conn, int(newEntryID.UserID), boardid) // needs to be implemented
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, boardmem)
}
func (conn *Handler) RemoveBoardMember(w http.ResponseWriter, r *http.Request) {
	boardID, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {
		utils.BadRequest(w, err.Error())
		return
	}
	username := chi.URLParam(r, "username")

	idToRemove, err := queries.GetUserByName(conn.Conn, username)
	if err != nil {
		utils.BadRequest(w, "user doesn't exist")
		return

	}

	if err = queries.DeleteBoardMember(conn.Conn, boardID, idToRemove.UserID); err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(w, fmt.Sprintf("card id:%d", boardID))
			return
		}
		utils.InternalServerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
