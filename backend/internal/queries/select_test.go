package queries

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
)

func TestSelectAll(t *testing.T) {

	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}

	rows := sqlmock.NewRows([]string{"UserID", "Username", "Email", "Password"}).
		AddRow(1, "Alice", "alice@example.com", "hashedpassword1").
		AddRow(2, "Bob", "bob@example.com", "hashedpassword2")

	mock.ExpectQuery("SELECT \\* FROM users").
		WillReturnRows(rows)

	users, err := SelectAll(actualDB)
	if err != nil {
		t.Fatalf("unexpected error when calling SelectAll with Test: %s", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
	if users[0].Username != "Alice" || users[1].Username != "Bob" {
		t.Fatalf("unexpected usernames: %v", users)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}

}
