package queries

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func CreateList(conn *db.Connection, l *models.List, boardID int64) (*models.List, error) {
	result, err := conn.Conn.Exec("INSERT INTO lists (board_id, name) VALUES (?, ?)",
		boardID,
		l.Name)
	if err != nil {
		return nil, fmt.Errorf("list not saved: %w", err)
	}

	//getting last created list id
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error assigning list id: %w", err)
	}

	list := &models.List{
		ListID:  id, //auto-increment stored here
		Name:    l.Name,
		BoardID: boardID,
		Cards:   nil,
	}

	return list, nil
}

func GetList(conn *db.Connection, l *models.List, boardID int64) ([]*models.List, error) {
	lists := []*models.List{}

	rows, err := conn.Conn.Query(`SELECT l.id, l.board_id, l.name, c.id, c.card_name, c.card_detail, c.list_id, c.colour
								FROM lists l
								LEFT JOIN card c ON l.id = c.list_id
								WHERE l.board_id = ?
								ORDER BY l.board_id, l.id, c.id;`, boardID)
	if err != nil {
		log.Printf("error: %v", err)
		return nil, fmt.Errorf("cannot execute query: %w", err)
	}
	defer rows.Close()

	cardMap := make(map[int64]*models.List)

	for rows.Next() {
		var (
			boardID     int64
			listID      sql.NullInt64
			listName    sql.NullString
			cardID      sql.NullInt64
			cardName    sql.NullString
			cardContent sql.NullString
			cardListID  sql.NullInt64
			cardColour  sql.NullString
		)

		if err := rows.Scan(
			&listID,
			&boardID,
			&listName,
			&cardID,
			&cardName,
			&cardContent,
			&cardListID,
			&cardColour,
		); err != nil {
			log.Printf("error: %v", err)
			return nil, fmt.Errorf("cannot scan row: %w", err)
		}

		card := models.Card{
			CardID:  cardID.Int64,
			Name:    cardName.String,
			Content: cardContent.String,
			ListID:  listID.Int64,
			Colour:  cardColour.String,
		}

		listExists, exists := cardMap[listID.Int64]
		if !exists {
			list := &models.List{
				ListID:  listID.Int64,
				BoardID: boardID,
				Name:    listName.String,
				Cards:   []models.Card{},
			}
			list.Cards = append(list.Cards, card)
			cardMap[listID.Int64] = list
		} else {
			listExists.Cards = append(listExists.Cards, card)
		}
	}

	for _, list := range cardMap {
		lists = append(lists, list)
	}

	log.Println(lists)
	return lists, nil
}

// thinking about this function, we should never be updating the BoardID once it is set
// the program will not have the ability to move lists between boards
// therefore the only thing that should actually be updateable as far as the list goes
// is its name
// if this doesn't work like this then i will tweak -emi

func UpdateList(conn *db.Connection, l *models.List) error {
	_, err := conn.Conn.Exec("UPDATE lists SET name = ? WHERE id = ?",
		l.Name,
		l.ListID,
	)
	if err != nil {
		return fmt.Errorf("card update failed: %w", err)
	}
	return nil
}

func DeleteList(conn *db.Connection, id int64) error {
	_, err := conn.Conn.Exec("DELETE from lists WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("list delete operation failed: %w", err)
	}
	return nil
}
