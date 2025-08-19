package main

import (
	"CRUDAPI/Controllers"
	"CRUDAPI/auth"
	"CRUDAPI/db"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gorilla/mux"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	// Initialize database
	db.Connect()
	defer db.DB.Close()

	// Create users table if it doesn't exist  just for safety
	_, err := db.DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(255) UNIQUE NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		panic(err)
	}

	// Creating  posts table if it doesn't exist just for safety
	_, err = db.DB.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id SERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			description TEXT NOT NULL,
			user_id INTEGER REFERENCES users(id)
		)
	`)
	if err != nil {
		panic(err)
	}

	r := mux.NewRouter()

	// Authentication routes
	r.HandleFunc("/signup", Controllers.SignupPage).Methods("GET")
	r.HandleFunc("/signup", Controllers.SignupHandler).Methods("POST")
	r.HandleFunc("/login", Controllers.LoginPage).Methods("GET")
	r.HandleFunc("/login", Controllers.LoginHandler).Methods("POST")

	// Protected routes
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(auth.AuthMiddleware)

	// Posts routes
	protected.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		posts, err := Controllers.GetAllPosts()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		templates.ExecuteTemplate(w, "posts.html", posts)
	}).Methods("GET")

	protected.HandleFunc("/posts/new", func(w http.ResponseWriter, r *http.Request) {
		templates.ExecuteTemplate(w, "create.html", nil)
	}).Methods("GET")

	protected.HandleFunc("/posts/{id}", func(w http.ResponseWriter, r *http.Request) {
		post, err := Controllers.GetPost(mux.Vars(r)["id"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		templates.ExecuteTemplate(w, "post_detail.html", post)
	}).Methods("GET")

	protected.HandleFunc("/posts/{id}/edit", func(w http.ResponseWriter, r *http.Request) {
		post, err := Controllers.GetPost(mux.Vars(r)["id"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		templates.ExecuteTemplate(w, "update.html", post)
	}).Methods("GET")

	// Handle form submissions
	protected.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		title := r.FormValue("title")
		description := r.FormValue("description")

		// Get current user from token
		cookie, _ := r.Cookie("token")
		claims, _ := auth.ValidateToken(cookie.Value)

		// Get user ID
		var userId uint
		err := db.DB.QueryRow("SELECT id FROM users WHERE username = $1", claims.Subject).Scan(&userId)
		if err != nil {
			http.Error(w, "Error getting user", http.StatusInternalServerError)
			return
		}

		// Create post with user ID
		err = db.DB.QueryRow(
			"INSERT INTO posts (title, description, user_id) VALUES ($1, $2, $3) RETURNING id",
			title, description, userId,
		).Scan(&userId)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}).Methods("POST")

	protected.HandleFunc("/posts/{id}", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		title := r.FormValue("title")
		description := r.FormValue("description")
		Controllers.UpdatePost(w, mux.Vars(r)["id"], title, description)
		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}).Methods("POST")

	protected.HandleFunc("/posts/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
		Controllers.Delete(w, r)
		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}).Methods("POST")

	// Logout route
	r.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	// Serve static files if any
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
