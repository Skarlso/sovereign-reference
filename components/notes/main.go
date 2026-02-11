package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

type Note struct {
	ID        int    `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func main() {
	var err error

	// Build connection string from environment variables
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}

	connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable",
		host, user, password, dbname)

	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	// Auto-create table
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id SERIAL PRIMARY KEY,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	)`)

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	http.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	http.HandleFunc("/notes/", handleNoteByID) // Must be before /notes
	http.HandleFunc("/notes", handleNotes)
	http.HandleFunc("/", serveUI)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleNotes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, content, created_at FROM notes ORDER BY created_at DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var notes []Note
		for rows.Next() {
			var n Note
			if err := rows.Scan(&n.ID, &n.Content, &n.CreatedAt); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			notes = append(notes, n)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(notes)

	case http.MethodPost:
		var n Note
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err := db.QueryRow(
			"INSERT INTO notes (content) VALUES ($1) RETURNING id, created_at",
			n.Content,
		).Scan(&n.ID, &n.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(n)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleNoteByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path /notes/{id}
	idStr := strings.TrimPrefix(r.URL.Path, "/notes/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		var n Note
		err := db.QueryRow("SELECT id, content, created_at FROM notes WHERE id = $1", id).
			Scan(&n.ID, &n.Content, &n.CreatedAt)
		if err == sql.ErrNoRows {
			http.Error(w, "Note not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(n)

	case http.MethodDelete:
		result, err := db.Exec("DELETE FROM notes WHERE id = $1", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			http.Error(w, "Note not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html>
<head>
    <title>Sovereign Notes</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        h1 { color: #333; }
        #notes { list-style: none; padding: 0; }
        .note { background: #f4f4f4; margin: 10px 0; padding: 15px; border-radius: 5px; }
        .note-content { margin: 10px 0; }
        .note-meta { font-size: 0.9em; color: #666; }
        button { background: #d9534f; color: white; border: none; padding: 5px 10px; cursor: pointer; border-radius: 3px; }
        button:hover { background: #c9302c; }
        #newNote { width: 100%; padding: 10px; margin: 10px 0; }
        #addBtn { background: #5cb85c; padding: 10px 20px; font-size: 1em; }
        #addBtn:hover { background: #4cae4c; }
    </style>
</head>
<body>
    <h1>Sovereign Notes</h1>
    <div>
        <textarea id="newNote" placeholder="Enter your note..." rows="3"></textarea>
        <button id="addBtn" onclick="addNote()">Add Note</button>
    </div>
    <ul id="notes"></ul>

    <script>
        function loadNotes() {
            fetch('/notes')
                .then(r => r.json())
                .then(notes => {
                    const list = document.getElementById('notes');
                    list.innerHTML = '';
                    (notes || []).forEach(note => {
                        const li = document.createElement('li');
                        li.className = 'note';
                        li.innerHTML = '<div class="note-content">' + note.content + '</div>' +
                            '<div class="note-meta">Created: ' + new Date(note.created_at).toLocaleString() +
                            ' <button onclick="deleteNote(' + note.id + ')">Delete</button></div>';
                        list.appendChild(li);
                    });
                });
        }

        function addNote() {
            const content = document.getElementById('newNote').value;
            if (!content) return;
            
            fetch('/notes', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ content })
            })
            .then(() => {
                document.getElementById('newNote').value = '';
                loadNotes();
            });
        }

        function deleteNote(id) {
            fetch('/notes/' + id, { method: 'DELETE' })
                .then(() => loadNotes());
        }

        loadNotes();
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
