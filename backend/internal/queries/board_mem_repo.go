package queries

import (
	"fmt"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func GetBoardMembers(conn *db.Connection, id int64) ([]*models.BoardMembers, error) {
	board_mems := []*models.BoardMembers{}
	rows, err := conn.Conn.Query(`SELECT * FROM boards_members WHERE board_id = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("could not get all board members: %w", err)
	}

	for rows.Next() {
		bm := &models.BoardMembers{}
		err := rows.Scan(
			&bm.BoardID,
			&bm.UserID)

		if err != nil {
			return nil, fmt.Errorf("could not scan row: %w", err)
		}

		board_mems = append(board_mems, bm)
	}

	return board_mems, nil
}

func AddBoardMember(conn *db.Connection, userID int, bID int64) (*models.BoardMembers, error) {
	m := &models.BoardMembers{}
	_, err := conn.Conn.Exec("INSERT INTO boards_members (board_id, user_id) VALUES (?, ?)", bID, userID)
	if err != nil {
		return nil, fmt.Errorf("board not updated: %w", err)
	}
	m.BoardID = bID
	m.UserID = int64(userID)
	return m, nil
}

func DeleteBoardMember(conn *db.Connection, bId int64, uId int64) error {
	var exists int
	err := conn.Conn.QueryRow(`SELECT 1 FROM boards_members WHERE board_id = ? AND user_id = ?`, bId, uId).Scan(&exists)
	if err != nil {
		return fmt.Errorf("could not find row: %v", err)
	}

	if exists > 0 {
		_, err := conn.Conn.Exec(`DELETE FROM boards_members WHERE board_id = ? AND user_id = ?`, bId, uId)

		if err != nil {
			return fmt.Errorf("could not delete row: %v", err)
		}
	}
	return nil
}
