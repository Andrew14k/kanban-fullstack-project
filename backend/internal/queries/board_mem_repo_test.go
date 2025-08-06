package queries

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func TestGetBoardMembers(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	rows := sqlmock.NewRows([]string{"board_id", "user_id"}).
		AddRow(1, 1)
	mock.ExpectQuery("SELECT \\* FROM boards_members WHERE board_id = \\?").WithArgs(1).WillReturnRows(rows)
	bm, err := GetBoardMembers(actualDB, 1)
	if err != nil {
		t.Fatalf("Error connecting to mock database")
		return
	}
	expected := &models.BoardMembers{
		BoardID: 1,
		UserID:  1,
	}
	if *bm[0] != *expected {
		t.Fatalf("Board Member data returned is not the same as the expected value ")
		return
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
func TestAddBoardMembers(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	bm := &models.BoardMembers{
		BoardID: 1,
		UserID:  1,
	}
	mock.ExpectExec(`INSERT INTO boards_members \(board_id, user_id\) VALUES \(\?, \?\)`).WithArgs(bm.BoardID, bm.UserID).WillReturnResult(sqlmock.NewResult(1, 1))
	createdbm, err := AddBoardMember(actualDB, int(bm.UserID), bm.BoardID)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if createdbm.BoardID != 1 || createdbm.UserID != 1 {
		t.Fatalf("Unexpected Data passed to board member")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestDeleteBoardMembers(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	insertedBoardID := int64(1)
	insertedUserID := int64(1)
	mock.ExpectQuery("SELECT 1 FROM boards_members WHERE board_id = \\? AND user_id = \\?").WithArgs(insertedBoardID, insertedUserID).WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	mock.ExpectExec(`DELETE FROM boards_members WHERE board_id = \? AND user_id = \?`).WithArgs(insertedBoardID, insertedUserID).WillReturnResult(sqlmock.NewResult(0, 1))
	err = DeleteBoardMember(actualDB, insertedBoardID, insertedUserID)
	if err != nil {
		t.Fatalf("unexpected error deleting board member: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
