package queries

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func TestGetList(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	rows := sqlmock.NewRows([]string{"id", "board_id", "name"}).
		AddRow(1, 1, "Suspiria")
	mock.ExpectQuery("SELECT \\* FROM lists WHERE board_id = \\?").WithArgs(1).WillReturnRows(rows)
	l := &models.List{}
	list, err := GetList(actualDB, l, 1)
	if err != nil {
		t.Fatalf("Error connecting to mock database: %s", err)
		return
	}
	expected := &models.List{
		ListID:  1,
		BoardID: 1,
		Name:    "Suspiria",
	}
	if list[0].Name != expected.Name || list[0].ListID != expected.ListID || list[0].BoardID != expected.BoardID {
		t.Fatalf("Card data returned  is not the same as the expected value ")
		return
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
func TestCreateList(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	list := &models.List{
		ListID:  1,
		BoardID: 1,
		Name:    "The Young Girls of Rochefort",
	}
	mock.ExpectExec(`INSERT INTO lists \(board_id, name\) VALUES \(\?, \?\)`).WithArgs(list.BoardID, list.Name).
		WillReturnResult(sqlmock.NewResult(1, 1)) //last returned id and number of rows affected respectively
	createdList, err := CreateList(actualDB, list, 1)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if createdList.ListID != 1 || createdList.Name != "The Young Girls of Rochefort" || createdList.BoardID != 1 {
		t.Fatalf("Unexpected Data passed to card")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestUpdateList(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	updatedList := &models.List{
		ListID:  1,
		BoardID: 1,
		Name:    "Rififi",
	}
	mock.ExpectExec("UPDATE lists").WithArgs(updatedList.Name, updatedList.ListID).WillReturnResult(sqlmock.NewResult(1, 1))
	erro := UpdateList(actualDB, updatedList)
	if erro != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestDeleteList(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	insertedListID := int64(1)
	mock.ExpectExec("DELETE from lists WHERE id = \\?").WithArgs(insertedListID).WillReturnResult(sqlmock.NewResult(0, 1))
	err = DeleteList(actualDB, insertedListID)
	if err != nil {
		t.Fatalf("unexpected error deleting list: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
