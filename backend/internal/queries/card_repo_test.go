package queries

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func TestGetCard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	rows := sqlmock.NewRows([]string{"id", "card_name", "card_detail", "list_id", "colour"}).
		AddRow(1, "Star Wars", "Film from 1977", 1, "Black")
	mock.ExpectQuery("SELECT \\* FROM cuatro_home.card WHERE id = \\?").WithArgs(1).WillReturnRows(rows)
	card, err := GetCard(actualDB, 1)
	if err != nil {
		t.Fatalf("Error connecting to mock database")
		return
	}
	expected := &models.Card{
		CardID:  1,
		Name:    "Star Wars",
		Content: "Film from 1977",
		ListID:  1,
		Colour:  "Black",
	}
	if *card != *expected {
		t.Fatalf("Card data returned is not the same as the expected value ")
		return
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
func TestCreateCard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	card := &models.Card{
		Name:    "True Stories",
		Content: "Film By David Byrne",
		ListID:  1,
		Colour:  "Black",
	}
	mock.ExpectExec(`INSERT INTO card \(card_name, card_detail, list_id, colour\) VALUES \(\?, \?, \?, \?\)`).WithArgs(card.Name, card.Content, card.ListID, card.Colour).
		WillReturnResult(sqlmock.NewResult(1, 1)) //last returned id and number of rows affected respectively
	createdCard, err := CreateCard(actualDB, card)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if createdCard.CardID != 1 || createdCard.Name != "True Stories" || createdCard.Content != "Film By David Byrne" || createdCard.ListID != 1 || createdCard.Colour != "Black" {
		t.Fatalf("Unexpected Data passed to card")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}

func TestUpdateCard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	updatedCard := &models.Card{
		CardID:  1,
		Name:    "The Secret In Their Eyes",
		Content: "Argentinian Film starring Ricardo Darin",
		ListID:  1,
		Colour:  "Blue",
	}
	mock.ExpectExec("UPDATE card").WithArgs(updatedCard.Name, updatedCard.Content, updatedCard.ListID, updatedCard.Colour, updatedCard.CardID).WillReturnResult(sqlmock.NewResult(1, 1))
	erro := UpdateCard(actualDB, updatedCard)
	if erro != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}

func TestDeleteCard(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	insertedCardID := int64(1)
	mock.ExpectExec("DELETE from card WHERE id = \\?").WithArgs(insertedCardID).WillReturnResult(sqlmock.NewResult(0, 1))
	err = DeleteCard(actualDB, insertedCardID)
	if err != nil {
		t.Fatalf("unexpected error deleting card: %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
