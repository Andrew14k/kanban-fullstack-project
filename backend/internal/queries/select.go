package queries

import (
	"fmt"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func SelectAll(c *db.Connection) ([]models.User, error) {
	var users []models.User
	rows, err := c.Conn.Query("SELECT * FROM users")
	if err != nil {
		return nil, fmt.Errorf("cannot execute query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.Email, &user.Password); err != nil {
			return nil, fmt.Errorf("cannot scan row: %w", err)
		}
		users = append(users, user)
	}

	return users, nil
}
