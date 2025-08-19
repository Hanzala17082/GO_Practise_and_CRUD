package Controllers

import (
	"CRUDAPI/auth"
	"CRUDAPI/db"
	"CRUDAPI/models"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

// Signup page
func SignupPage(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "signup.html", nil)
}

// Signup handler
func SignupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Validate required fields
		if username == "" || email == "" || password == "" {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "All fields are required",
			})
			return
		}

		// Check if username already exists
		var exists bool
		err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", username).Scan(&exists)
		if err != nil {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Database error",
			})
			return
		}
		if exists {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Username already exists",
			})
			return
		}

		// Check if email already exists
		err = db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email).Scan(&exists)
		if err != nil {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Database error",
			})
			return
		}
		if exists {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Email already exists",
			})
			return
		}

		// Hash password
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Error processing password",
			})
			return
		}

		// Create user
		_, err = db.DB.Exec("INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3)",
			username, email, string(hashed))

		if err != nil {
			tmpl.ExecuteTemplate(w, "signup.html", map[string]interface{}{
				"Error": "Error creating user. Please try again.",
			})
			return
		}

		// Redirect to login page after successful signup
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	tmpl.ExecuteTemplate(w, "signup.html", nil)
}

// login page
func LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "login.html", nil)
}

// Login handler
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		// Validate required fields
		if username == "" || password == "" {
			tmpl.ExecuteTemplate(w, "login.html", map[string]interface{}{
				"Error": "Both username and password are required",
			})
			return
		}

		var user models.User
		var storedHash string

		err := db.DB.QueryRow("SELECT id, username, password_hash FROM users WHERE username = $1",
			username).Scan(&user.ID, &user.Username, &storedHash)

		if err != nil {
			tmpl.ExecuteTemplate(w, "login.html", map[string]interface{}{
				"Error": "Invalid username or password",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)); err != nil {
			tmpl.ExecuteTemplate(w, "login.html", map[string]interface{}{
				"Error": "Invalid username or password",
			})
			return
		}
		// Generate JWT token
		token, err := auth.CreateToken(user.Username)
		if err != nil {
			http.Error(w, "Error creating token", http.StatusInternalServerError)
			return
		}

		// Setting token in a cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
		})

		http.Redirect(w, r, "/posts", http.StatusSeeOther)
		return
	}
	tmpl.ExecuteTemplate(w, "login.html", nil)
}
