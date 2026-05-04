package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// application holds the database connection pool shared across all handlers.
type application struct {
	db *sql.DB
}

// main is the entry point. It connects to the database and starts the server.
func main() {
	dsn := "postgres://belizeholidays:belizeholidays@localhost/belizeholidays?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	log.Println("Starting server on :4000")
	err = serve(app)
	log.Fatal(err)
}

// openDB creates and verifies the database connection pool.
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxIdleTime(15 * time.Minute)

	// Verify the database is reachable before the server starts.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	log.Println("Database connection pool established")
	return db, nil
}
