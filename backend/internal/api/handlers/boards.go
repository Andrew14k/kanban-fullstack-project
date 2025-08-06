package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/middleware"
	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
	"github.com/emilia-green/kanban-fullstack-project/internal/queries"
	"github.com/go-chi/chi/v5"
)

// these are prototype functions that need to be modified to fit in with the sql queries that will soon appear
// all path and param names in this are subject to change
func GetBoardID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing board ID from path: %v", r.URL.Path)
	}
	return id, nil
}

func (conn *Handler) GetBoard(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing board ID from path: %v", r.URL.Path)
	}

	board, err := queries.GetBoard(conn.Conn, int(id)) // route subject to change ofc
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, board)
}

func (conn *Handler) GetBoards(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing board ID from path: %v", r.URL.Path)
	}
	board, err := queries.GetBoards(conn.Conn, int(id)) 
	if err != nil {
		fmt.Printf("error parsing board ID from path: %v", r.URL.Path)
		utils.InternalServerError(w, err)
		return
	}

	fmt.Println("returned boards", board)
	utils.OK(w, board)
}

func (conn *Handler) CreateBoard(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextKey("user_id")).(int)
	b := &models.Board{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(b); err != nil {
		log.Printf("error decoding board data: %v", err)
		utils.BadRequest(w, fmt.Sprintf("invalid board data: %v", err))
		return
	}

	newBoard, err := queries.CreateBoard(conn.Conn, b, int64(userID))
	if err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}

	boards, err := queries.GetBoards(conn.Conn, (userID)) 
	if err != nil {
		fmt.Printf("error getting boards from Create Board fn: %v", r.URL.Path)
		utils.InternalServerError(w, err)
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/boards/%v", newBoard.BoardID))
	utils.OK(w, boards)
}

func (conn *Handler) DeleteBoard(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {

		log.Print("Error parsing BoardID", err)
		utils.BadRequest(w, err.Error())
		return
	}

	if err = queries.DeleteBoard(conn.Conn, id); err != nil {
		if err == sql.ErrNoRows {
			log.Print("Error deleting Board", err)
			utils.NotFound(w, fmt.Sprintf("board id:%d", id))
			return
		}
		utils.InternalServerError(w, err)
		return
	}
	utils.OK(w, fmt.Sprintf("Board %d has been deleted", id))
}
