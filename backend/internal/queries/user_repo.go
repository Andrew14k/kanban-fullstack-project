package queries

import (
	"database/sql"
	"fmt"

	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func CreateNewUser(c *db.Connection, u models.User) error {
	_, err := c.Conn.Exec("INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		u.Username,
		u.Email,
		u.Password)
	if err != nil {
		return fmt.Errorf("user not saved: %w", err)
	}
	return nil
}
func GetIDAndPassword(c *db.Connection, email string) (int, string, error) {
	var id int
	var hash string
	err := c.Conn.QueryRow("SELECT id, password FROM users WHERE email = ?", email).Scan(&id, &hash)
	return id, hash, err
}
func CheckUserExists(c *db.Connection, username string) (*models.User, error) {
	var u *models.User
	results, err := c.Conn.Query("SELECT 1 FROM users WHERE username = ?", username)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no use found with this username %w", err)
	}
	defer results.Close()
	for results.Next() {
		u = &models.User{}
		err := results.Scan(&u.UserID, &u.Username, &u.Email, &u.Password)
		if err != nil {
			return nil, fmt.Errorf("issue scanning in the user %w", err)
		}
	}
	return u, nil
}

func GetUserByID(c *db.Connection, id int) (*models.User, error) {
	results, err := c.Conn.Query("SELECT id, username, email FROM users WHERE id = ?", id)
	if err != nil {
		return nil, fmt.Errorf("database query error: %w", err)
	}
	defer results.Close()
	
	if !results.Next() {
		return nil, fmt.Errorf("no user found with this id")
	}
	
	u := &models.User{}
	err = results.Scan(&u.UserID, &u.Username, &u.Email)
	if err != nil {
		return nil, fmt.Errorf("issue scanning user data: %w", err)
	}

	return u, nil
}

func GetUserByName(c *db.Connection, name string) (*models.User, error) {
	u := &models.User{}
	row := c.Conn.QueryRow("SELECT id, username, email FROM users WHERE username = ?", name)
	err := row.Scan(
		&u.UserID,
		&u.Username,
		&u.Email)
	if err != nil {
		return nil, err
	}
	return u, nil
}
