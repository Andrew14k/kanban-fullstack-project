package server

import (
	"net/http"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/handlers"
	m "github.com/emilia-green/kanban-fullstack-project/internal/api/middleware"
	"github.com/emilia-green/kanban-fullstack-project/internal/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func Router(conn *db.Connection) http.Handler {

	h := &handlers.Handler{Conn: conn}
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.Use(
		middleware.RequestID,
		middleware.RealIP,
		middleware.Recoverer,
	)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("cuatro DB API v1.0"))
	})

	r.Post("/register", h.Register)
	r.Post("/login", h.Login)
	r.Post("/logout", h.Logout)
	r.Get("/profile", h.Profile)

	r.Group(func(r chi.Router) {
		r.Use(m.AuthMiddleware)

		r.Get("/users/{username}", h.GetUser)

		r.Route("/users/{userID}/boards", func(r chi.Router) {
			r.Post("/", h.CreateBoard)
			r.Get("/", h.GetBoards)
			r.Get("/{id}", h.GetBoard)
		})

		//open endpoint
		//if boardid dooesn't exist?
		r.Delete("/boards/{boardID}", h.DeleteBoard)

		r.Route("/boards/{boardID}/lists", func(r chi.Router) {
			r.Get("/", h.GetList)
			r.Post("/", h.CreateList)
		})

		r.Patch("/lists/{listID}", h.UpdateList)
		r.Delete("/lists/{listID}", h.DeleteList)

		r.Route("/boards/{boardID}/members", func(r chi.Router) {
			r.Post("/{nameToAdd}", h.AddBoardMember)
			r.Get("/", h.GetBoardMembers)
			r.Delete("/{username}", h.RemoveBoardMember)
		})

		r.Route("/lists/{listID}/cards", func(r chi.Router) {
			r.Post("/", h.CreateCard)
		})

		r.Route("/cards/{cardID}", func(r chi.Router) {
			r.Patch("/", h.UpdateCard)
			r.Delete("/", h.DeleteCard)
		})
	})

	return r
}
