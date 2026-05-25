package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Message struct {
	ID        int       `json:"id"`
	Nickname  string    `json:"nickname"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

const adminPassword = "admin123"
const maxContentLength = 100

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./messages.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/", serveStatic)
	http.HandleFunc("/api/messages", handleMessages)
	http.HandleFunc("/api/messages/", handleMessageByID)

	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Admin password: admin123")
	panic(http.ListenAndServe(":8080", nil))
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.ServeFile(w, r, "./static/index.html")
		return
	}
	http.ServeFile(w, r, "./static/"+r.URL.Path)
}

func handleMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		getMessages(w, r)
	case http.MethodPost:
		addMessage(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleMessageByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/api/messages/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}

	adminPwd := r.Header.Get("X-Admin-Password")
	if adminPwd != adminPassword {
		http.Error(w, "Invalid admin password", http.StatusUnauthorized)
		return
	}

	result, err := db.Exec("DELETE FROM messages WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Message not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func getMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, nickname, content, created_at FROM messages ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		var createdAtStr string
		if err := rows.Scan(&msg.ID, &msg.Nickname, &msg.Content, &createdAtStr); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		msg.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		messages = append(messages, msg)
	}

	json.NewEncoder(w).Encode(messages)
}

func addMessage(w http.ResponseWriter, r *http.Request) {
	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if msg.Nickname == "" {
		http.Error(w, "Nickname is required", http.StatusBadRequest)
		return
	}
	if msg.Content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
		return
	}
	runes := []rune(msg.Content)
	if len(runes) > maxContentLength {
		http.Error(w, fmt.Sprintf("留言最多100字，当前%d字", len(runes)), http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO messages (nickname, content) VALUES (?, ?)", msg.Nickname, msg.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	msg.ID = int(id)
	msg.CreatedAt = time.Now()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(msg)
}
