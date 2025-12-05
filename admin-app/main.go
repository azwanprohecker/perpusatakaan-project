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

	tmpl = template.Must(template.ParseFiles("templates/admin.html"))

	http.HandleFunc("/", adminPage)
	http.HandleFunc("/return", returnBook)
	log.Println("Admin App running on port 8081")
	http.ListenAndServe(":8081", nil)
}

func adminPage(w http.ResponseWriter, r *http.Request) {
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

func returnBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	bookID := r.FormValue("book_id")
	_, err := dbpool.Exec(context.Background(),
		"UPDATE books SET status = 'available' WHERE id = $1", bookID)

	if err != nil {
		log.Printf("Error returning book: %v", err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}