package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
	"github.com/emilia-green/kanban-fullstack-project/internal/queries"
	"github.com/go-chi/chi/v5"
)

// // these are prototype functions that need to be modified to fit in with the sql queries that will soon appear
// // all path and param names in this are subject to change

// func GetListID(r *http.Request) (int64, error) {
// 	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
// 	if err != nil {
// 		return 0, fmt.Errorf("error parsing list ID from path: %v", r.URL.Path)
// 	}
// 	return id, nil
// }

func (conn *Handler) GetList(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing board ID from path: %v", err)
	}

	l := &models.List{}
	list, err := queries.GetList(conn.Conn, l, id)
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, list)
}

func (conn *Handler) CreateList(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "boardID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", err)
	}

	l := &models.List{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(l); err != nil {
		log.Printf("error decoding list data: %v", err)
		utils.BadRequest(w, fmt.Sprintf("invalid list data: %v", err))
		return
	}

	newList, err := queries.CreateList(conn.Conn, l, id) // takes in models.List and l is *models.List
	if err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}

	list, err := queries.GetList(conn.Conn, l, id)
	if err != nil {
		utils.InternalServerError(w, err)
	}

	w.Header().Set("Location", fmt.Sprintf("/lists/%v", newList.ListID))
	utils.OK(w, list)
}

func (conn *Handler) UpdateList(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "listID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", err)
	}

	list := &models.List{}
	list.ListID = id
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(list)
	if err != nil {
		utils.BadRequest(w, fmt.Sprintf("error parsing list field in request: %v", err))
		return
	}

	if err = queries.UpdateList(conn.Conn, list); err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}
	utils.OK(w, fmt.Sprintf("List %d has been updated", id))
}

func (conn *Handler) DeleteList(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "listID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", err)
	}

	if err = queries.DeleteList(conn.Conn, id); err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(w, fmt.Sprintf("list id:%d", id))
			return
		}
		utils.InternalServerError(w, err)
		return
	}
	utils.OK(w, fmt.Sprintf("List %d has been deleted", id))
}
