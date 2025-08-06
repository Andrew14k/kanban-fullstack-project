package queries

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func TestGetBoard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}

	rows := sqlmock.NewRows([]string{"BoardID", "Name", "UserID"}).
		AddRow(1, "Dario Argento Films", 101)

	mock.ExpectQuery("SELECT \\* FROM boards WHERE id = \\?").WithArgs(1).
		WillReturnRows(rows)

	boards, err := GetBoard(actualDB, 1)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(boards) != 1 || boards[0].Name != "Dario Argento Films" {
		t.Fatalf("unexpected boards data: %v", boards)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestDeleteBoards(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	insertedBoardID := int64(1)
	mock.ExpectQuery("SELECT 1 FROM boards WHERE id = \\?").WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1)) //create a new row with the expected data fields
	//as this will be the row that needs to be returned
	mock.ExpectExec("DELETE from boards WHERE id = \\?").WithArgs(insertedBoardID).WillReturnResult(sqlmock.NewResult(0, 1))
	err = DeleteBoard(actualDB, insertedBoardID)
	if err != nil {
		t.Fatalf("unexpected error deleting board: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestCreateBoard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	board := &models.Board{
		BoardID: 1,
		Name:    "Sofia Coppola Films",
		UserID:  1,
	}
	mock.ExpectExec(`INSERT INTO boards \(board_name, user_id\) VALUES \(\? , \?\)`).WithArgs(board.Name, board.UserID).
		WillReturnResult(sqlmock.NewResult(1, 1)) //last returned id and number of rows affected respectively
	mock.ExpectExec(`INSERT INTO boards_members \(board_id, user_id\) VALUES \(\? , \?\)`).WithArgs(board.BoardID, board.UserID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	createdBoard, err := CreateBoard(actualDB, board, 1)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if createdBoard.BoardID != 1 || createdBoard.Name != "Sofia Coppola Films" {
		t.Fatalf("Unexpected Data passed to board")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestGetBoards(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	boardRows := sqlmock.NewRows([]string{"id", "board_name"}).
		AddRow(1, "John Ford Films")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT b.id, b.board_name
        FROM boards b
        JOIN boards_members bm ON b.id = bm.board_id
        WHERE bm.user_id = ?;`)).WithArgs(1).WillReturnRows(boardRows) //apparently regexp.QuoteMeta is needed for multiline queries
	boards, err := GetBoards(actualDB, 1)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(boards) != 1 || boards[0].Name != "John Ford Films" {
		t.Fatalf("unexpected boards data: %v", boards)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
