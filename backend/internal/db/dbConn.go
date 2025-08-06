package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Connection struct {
	Conn *sql.DB // global db connection
}

func (c *Connection) New() error { // creates a new connection to the database and returns an error if something went wrong
	const maxAttempts = 5

	var err error
	extraTime := 2 * time.Second

	gev := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", // uses the .env db variables to connect to database
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"))

	for att := 1; att <= maxAttempts; att++ { // database connection attempt
		log.Printf("Attempt %d: Connecting to database...", att)
		c.Conn, err = sql.Open("mysql", gev)
		if err != nil {
			err = c.Conn.Ping()
		}
		if err == nil {
			log.Println("Successfully connected to MySQL!")
			return nil
		}
		log.Printf("Failed to connect: %v", err)
		if att < maxAttempts {
			log.Printf("Retrying in %s...\n", extraTime)
			time.Sleep(extraTime)
			extraTime *= 2 // exponential backoff
		}
	}

	return fmt.Errorf("could not connect to database after %d attempts: %w", maxAttempts, err) // returns error when connection is not possible
}

func (c *Connection) Close() {
	c.Conn.Close()
}
