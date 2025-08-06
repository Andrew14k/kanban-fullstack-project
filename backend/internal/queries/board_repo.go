package queries

import (
	"database/sql"
	"fmt"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
	"github.com/go-sql-driver/mysql"
)

func GetBoard(conn *db.Connection, id int) ([]*models.Board, error) {
	boards := []*models.Board{}
	rows, err := conn.Conn.Query("SELECT * FROM boards WHERE id = ?", id)
	if err != nil {
		return nil, fmt.Errorf("issue running boards query %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		b := &models.Board{}
		err := rows.Scan(&b.BoardID, &b.Name, &b.UserID)
		if err != nil {
			continue
		}
		boards = append(boards, b)
	}
	return boards, nil
}
func CreateBoard(conn *db.Connection, b *models.Board, uID int64) (*models.Board, error) {
	res, err := conn.Conn.Exec("INSERT INTO boards (board_name, user_id) VALUES (? , ?)", b.Name, uID)
	if err != nil {
		return nil, fmt.Errorf("board not created: %w", err)
	}
	bID, err := res.LastInsertId()
	if err != nil {
		fmt.Println("error getting last insert", err)
		return &models.Board{}, nil
	}
	_, err = conn.Conn.Exec("INSERT INTO boards_members (board_id, user_id) VALUES (? , ?)", bID, uID)
	if err != nil {
		if sqlErr, ok := err.(*mysql.MySQLError); ok {
			fmt.Println("SQL Error:", sqlErr.Message)
		} else {
			fmt.Println("General Error:", err)
		}
	}

	insertedBoard := &models.Board{
		BoardID: bID,
		Name:    b.Name,
		UserID:  uID,
	}
	return insertedBoard, nil
}

func DeleteBoard(conn *db.Connection, bId int64) error {
	var exists int
	err := conn.Conn.QueryRow(`SELECT 1 FROM boards WHERE id = ?`, bId).Scan(&exists)
	if err != nil {
		fmt.Print("Error : board doesn't exist ", err)
		return fmt.Errorf("could not find row: %v", err)
	}

	if exists > 0 {
		_, err := conn.Conn.Exec("DELETE from boards WHERE id = ?", bId)
		if err != nil {
			fmt.Print("error deleting board  ", err)
			return fmt.Errorf("board delete operation failed: %w", err)
		}
	}

	return nil
}

func GetBoards(conn *db.Connection, id int) ([]*models.Board, error) {
	query := `
		SELECT 
			b.id AS board_id, b.board_name AS board_name,
			l.id AS list_id, l.name AS list_name,
		     c.id AS card_id, c.card_name, c.card_detail AS card_details, c.colour
 		FROM boards b
		JOIN boards_members bm ON b.id = bm.board_id
		LEFT JOIN lists l ON l.board_id = b.id
		LEFT JOIN card c ON c.list_id = l.id
		WHERE bm.user_id = ?
		ORDER BY b.id, l.id, c.id;
	`

	rows, err := conn.Conn.Query(query, id)
	if err != nil {
		return nil, fmt.Errorf("query error: %v", err)
	}
	defer rows.Close()

	boardMap := make(map[int64]*models.Board)
	listMap := make(map[int64]*models.List)

	for rows.Next() {
		var (
			boardID     int64
			boardName   string
			listID      sql.NullInt64
			listName    sql.NullString
			cardID      sql.NullInt64
			cardName    sql.NullString
			cardContent sql.NullString
			cardColour  sql.NullString
		)

		if err := rows.Scan(
			&boardID, &boardName,
			&listID, &listName,
			&cardID, &cardName, &cardContent, &cardColour,
		); err != nil {
			return nil, fmt.Errorf("scan error: %v", err)
		}

		board, exists := boardMap[boardID]
		if !exists {
			board = &models.Board{
				BoardID: boardID,
				Name:    boardName,
				UserID:  int64(id),
				Lists:   []*models.List{},
			}
			boardMap[boardID] = board
		}

		if listID.Valid {
			list, exists := listMap[listID.Int64]
			if !exists {
				list = &models.List{
					ListID:  listID.Int64,
					BoardID: boardID,
					Name:    listName.String,
					Cards:   []models.Card{},
				}
				board.Lists = append(board.Lists, list)
				listMap[listID.Int64] = list
			}

			if cardID.Valid {
				card := models.Card{
					CardID:  cardID.Int64,
					Name:    cardName.String,
					Content: cardContent.String,
					ListID:  listID.Int64,
					Colour:  cardColour.String,
				}
				list.Cards = append(list.Cards, card)
			}
		}
	}

	boards := []*models.Board{}
	for _, board := range boardMap {
		boards = append(boards, board)
	}

	return boards, nil
}
