package main

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, _ := sql.Open("sqlite3", "test.db")

	userInput := "' OR 1=1 --"
	query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", userInput)

	rows, _ := db.Query(query)
	defer rows.Close()
}
