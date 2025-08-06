package queries

import (
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
)

func TestCreateUser(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	testUser := &models.User{
		Username: "Steven",
		Email:    "jurassicpark@gmail.com",
		Password: "ETPhoneHome123",
	}
	mock.ExpectExec(`INSERT INTO users \(username, email, password\) VALUES \(\?, \?, \?\)`).WithArgs(testUser.Username, testUser.Email, testUser.Password).
		WillReturnResult(sqlmock.NewResult(1, 1))
	erro := CreateNewUser(actualDB, *testUser)
	if erro != nil {
		t.Fatalf("Creating New User Failed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled expectations: %s", err)
	}
}
func TestGetUserIDAndPassword(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	if err != nil {
		t.Fatalf("Error connecting to mock database")
		return
	}
	rows := sqlmock.NewRows([]string{"id", "password"}).
		AddRow(1, "CatLover101")
	mock.ExpectQuery("SELECT id, password FROM users WHERE email = \\?").WithArgs("Varda@france.com").WillReturnRows(rows)
	actualID, actualPassword, err := GetIDAndPassword(actualDB, "Varda@france.com")
	encryptedPassword := []byte("CatLover101")
	if actualID != 1 || actualPassword != string(encryptedPassword) {
		fmt.Println(actualPassword)
		t.Fatalf("User data returned is not the expected data %s", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
func TestCheckUserExists(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	if err != nil {
		t.Fatalf("Error connecting to mock database")
		return
	}
	rows := sqlmock.NewRows([]string{"id", "username", "email", "password"}).
		AddRow(1, "Wes", "BudapestHotel@gmail.com", "Murray89")
	mock.ExpectQuery("SELECT 1 FROM users WHERE username = \\?").WithArgs("Wes").WillReturnRows(rows)
	expectedUser := &models.User{
		UserID:   1,
		Username: "Wes",
		Email:    "BudapestHotel@gmail.com",
		Password: "Murray89",
	}
	actualUser, err := CheckUserExists(actualDB, "Wes")
	if *expectedUser != *actualUser {
		t.Fatalf("Data passed to user is not what was expected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
func TestGetUserByName(t *testing.T) {
	mockedDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockedDB.Close()

	actualDB := &db.Connection{
		Conn: mockedDB,
	}
	if err != nil {
		t.Fatalf("Error connecting to mock database")
		return
	}
	rows := sqlmock.NewRows([]string{"id", "username", "email"}).
		AddRow(1, "Ryan", "sinners@bt.com")
	mock.ExpectQuery("SELECT id, username, email FROM users WHERE username = \\?").WithArgs("Ryan").WillReturnRows(rows)
	expectedUser := &models.User{
		UserID:   1,
		Username: "Ryan",
		Email:    "sinners@bt.com",
	}
	actualUser, err := GetUserByName(actualDB, "Ryan")
	if *expectedUser != *actualUser {
		t.Fatalf("Data passed to user is not what was expected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
		return
	}
}
