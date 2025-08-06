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

// these are prototype functions that need to be modified to fit in with the sql queries that will soon appear
// all path and param names in this are subject to change

func GetCardID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "card_id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing card ID from path: %v", r.URL.Path)
	}
	return id, nil
}

func (conn *Handler) GetCard(w http.ResponseWriter, r *http.Request) {
	id, _ := GetCardID(r)
	card, err := queries.GetCard(conn.Conn, id) // route subject to change ofc
	if err != nil {
		utils.InternalServerError(w, err)
	}
	utils.OK(w, card)
}

func (conn *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	c := &models.Card{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(c); err != nil {
		log.Printf("error decoding card data: %v", err)
		utils.BadRequest(w, fmt.Sprintf("invalid card data: %v", err))
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "listID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", r.URL.Path)
	}
	c.ListID = id

	newCard, err := queries.CreateCard(conn.Conn, c)
	if err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/cards/%v", newCard.CardID))
	utils.OK(w, newCard)
}

// cardID not needed?
func (conn *Handler) UpdateCard(w http.ResponseWriter, r *http.Request) {
	cardID, err := strconv.ParseInt(chi.URLParam(r, "cardID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", r.URL.Path)
		utils.InternalServerError(w, "error parsing card id")
	}

	card := &models.Card{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(card)
	if err != nil {
		utils.BadRequest(w, fmt.Sprintf("error parsing card field in request: %v", err))
		return
	}

	if cardID != card.CardID {
		utils.BadRequest(w, "card id does not match resource")
		return
	}

	if err = queries.UpdateCard(conn.Conn, card); err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}
	utils.OK(w, card)
}

func (conn *Handler) DeleteCard(w http.ResponseWriter, r *http.Request) {
	cardID, err := strconv.ParseInt(chi.URLParam(r, "cardID"), 10, 64)
	if err != nil {
		fmt.Printf("error parsing list ID from path: %v", r.URL.Path)
		utils.InternalServerError(w, "error parsing card id")
	}

	if err = queries.DeleteCard(conn.Conn, cardID); err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(w, fmt.Sprintf("card id:%d", cardID))
			return
		}
		utils.InternalServerError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
