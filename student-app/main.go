package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Status string
}

var dbpool *pgxpool.Pool
var tmpl *template.Template

func main() {
	var err error
	dbpool, err = pgxpool.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbpool.Close()

	tmpl = template.Must(template.ParseFiles("templates/student.html"))

	http.HandleFunc("/", studentPage)
	http.HandleFunc("/borrow", borrowBook)
	log.Println("Student App running on port 8080")
	http.ListenAndServe(":8080", nil)
}

func studentPage(w http.ResponseWriter, r *http.Request) {
	rows, err := dbpool.Query(context.Background(), "SELECT id, title, author, status FROM books ORDER BY id")
	if err != nil {
		http.Error(w, "Failed to fetch books", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Status); err != nil {
			log.Printf("Error scanning book: %v", err)
			continue
		}
		books = append(books, b)
	}

	tmpl.Execute(w, books)
}

func borrowBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	bookID := r.FormValue("book_id")
	// Update status HANYA jika statusnya 'available'
	cmd, err := dbpool.Exec(context.Background(),
		"UPDATE books SET status = 'borrowed' WHERE id = $1 AND status = 'available'", bookID)

	if err != nil {
		log.Printf("Error borrowing book: %v", err)
	} else if cmd.RowsAffected() == 0 {
		log.Printf("Book with ID %s is not available or does not exist.", bookID)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}