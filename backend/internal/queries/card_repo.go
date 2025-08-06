package queries

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

// idk if we need this? but i made it anyway

func GetAllCardsFromList(conn *db.Connection, ListID int64) ([]*models.Card, error) {
	cards := []*models.Card{}
	rows, err := conn.Conn.Query(`SELECT
                                card.id,
                                card.card_name,
                                card.card_detail,
                                card.list_id,
                                card.colour
                            FROM card
                            INNER JOIN lists ON card.list_id = lists.id
                            WHERE card.list_id = ?
                            `, ListID)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no cards found: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		card := &models.Card{}
		err := rows.Scan(
			&card.CardID,
			&card.Name,
			&card.Content,
			&card.ListID,
			&card.Colour,
		)

		if err != nil {
			log.Printf("failed to scan row: %v", err)
			continue
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func GetCard(conn *db.Connection, cardId int64) (*models.Card, error) { // get card from database
	c := &models.Card{}
	row, err := conn.Conn.Query(`SELECT * FROM cuatro_home.card WHERE id = ?`, cardId)

	if err != nil {
		return nil, fmt.Errorf("could not load card: %w", err)
	}

	row.Scan(&c.CardID, &c.Name, &c.Content, &c.ListID, &c.Colour)
	return c, nil
}

// should work, but if not will have to add placeholder list_id and redeclare -emi

func CreateCard(conn *db.Connection, c *models.Card) (*models.Card, error) {
	result, err := conn.Conn.Exec("INSERT INTO card (card_name, card_detail, list_id, colour) VALUES (?, ?, ?, ?)",
		c.Name,
		c.Content,
		c.ListID,
		c.Colour)
	if err != nil {
		return nil, fmt.Errorf("card not saved: %w", err)
	}

	//auto-increment card id
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error assigning card id: %w", err)
	}

	card := &models.Card{
		CardID:  id, //auto-increment stored here
		Name:    c.Name,
		Content: c.Content,
		ListID:  c.ListID,
		Colour:  c.Colour,
	}

	return card, nil
}

func UpdateCard(conn *db.Connection, c *models.Card) error {
	_, err := conn.Conn.Exec("UPDATE card SET card_name = ?, card_detail = ?, list_id = ?, colour = ? WHERE id = ?",
		c.Name,
		c.Content,
		c.ListID,
		c.Colour,
		c.CardID,
	)
	if err != nil {
		return fmt.Errorf("card update failed: %w", err)
	}
	return nil
}

func DeleteCard(conn *db.Connection, id int64) error {
	_, err := conn.Conn.Exec("DELETE from card WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("card delete operation failed: %w", err)
	}
	return nil
}
