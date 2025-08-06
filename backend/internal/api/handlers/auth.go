package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/middleware"
	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/emilia-green/kanban-fullstack-project/internal/models"
	"github.com/emilia-green/kanban-fullstack-project/internal/queries"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Handler struct {
	Conn *db.Connection // use global db connection
}

func tokenGeneration(id int, secret string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(expiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (conn *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		fmt.Println("Error unmarshalling user on Register : %w", err)
		utils.BadRequest(w, "Error registering user")
		return

	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	user.Password = string(hash)
	err = queries.CreateNewUser(conn.Conn, user)
	if err != nil {
		utils.InternalServerError(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := map[string]interface{}{
		"success": true,
		"message": "Registration successful",
	}
	json.NewEncoder(w).Encode(response)
}

func (conn *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var c Credentials
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		fmt.Println("Error unmarshalling user : %w", err)
		utils.BadRequest(w, "invalid details")
		return

	}
	var id int
	var hash, access, refresh string
	id, hash, err = queries.GetIDAndPassword(conn.Conn, c.Email)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil {
		utils.Unauthorised(w, "Incorrect Password Given")
		return
	}
	access, _ = tokenGeneration(id, os.Getenv("JWT_SECRET"), 24*time.Hour)
	refresh, _ = tokenGeneration(id, os.Getenv("REFRESH_SECRET"), 7*24*time.Hour)
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		HttpOnly: true,
		Path:     "/",
	})

	user, err := queries.GetUserByID(conn.Conn, id)
	if err != nil || user == nil {
		fmt.Println("error finding user by ID : %w", err)
		utils.BadRequest(w, "invalid user")
		return

	}
	utils.OK(w, map[string]any{"access_token": access, "user": user})
}

func (conn *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HttpOnly: true,
		Expires:  time.Unix(0, 0),
		Path:     "/",
	})
	w.WriteHeader(http.StatusOK)
}
func (conn *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextKey("user_id")).(int)
	utils.OK(w, map[string]interface{}{"user_id": userID})
}

// test function select * from users

func (conn *Handler) TestSelect(w http.ResponseWriter, r *http.Request) {
	users, err := queries.SelectAll(conn.Conn)
	if err != nil {
		log.Println(err)
		utils.InternalServerError(w, err)
	}
	utils.OK(w, users)
}
