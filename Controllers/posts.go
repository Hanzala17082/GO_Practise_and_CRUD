package Controllers

import (
	"CRUDAPI/db"
	"CRUDAPI/models"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetAllPosts() ([]models.POST, error) {
	rows, err := db.DB.Query("SELECT id, title, description FROM posts ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.POST
	for rows.Next() {
		var p models.POST
		if err := rows.Scan(&p.ID, &p.Title, &p.Description); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func GetPost(idStr string) (*models.POST, error) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return nil, err
	}

	var p models.POST
	err = db.DB.QueryRow("SELECT id, title, description FROM posts WHERE id=$1", id).
		Scan(&p.ID, &p.Title, &p.Description)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreatePost(w http.ResponseWriter, title, description string) error {
	var p models.POST
	p.Title = title
	p.Description = description

	err := db.DB.QueryRow(
		"INSERT INTO posts (title, description) VALUES ($1, $2) RETURNING id",
		p.Title, p.Description,
	).Scan(&p.ID)
	return err
}

func UpdatePost(w http.ResponseWriter, idStr, title, description string) error {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return err
	}

	_, err = db.DB.Exec("UPDATE posts SET title=$1, description=$2 WHERE id=$3",
		title, description, id)
	return err
}

func Create(w http.ResponseWriter, r *http.Request) {
	var p models.POST
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if err := db.DB.QueryRow(
		"INSERT INTO posts (title, description) VALUES ($1, $2) RETURNING id",
		p.Title, p.Description,
	).Scan(&p.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func Read(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, title, description FROM posts ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var out []models.POST
	for rows.Next() {
		var p models.POST
		if err := rows.Scan(&p.ID, &p.Title, &p.Description); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, p)
	}
	json.NewEncoder(w).Encode(out)
}

func ReadWithID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var p models.POST
	err = db.DB.QueryRow("SELECT id, title, description FROM posts WHERE id=$1", id).
		Scan(&p.ID, &p.Title, &p.Description)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(p)
}

func Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var p models.POST
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("UPDATE posts SET title=$1, description=$2 WHERE id=$3",
		p.Title, p.Description, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	p.ID = uint(id)
	json.NewEncoder(w).Encode(p)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("DELETE FROM posts WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}
