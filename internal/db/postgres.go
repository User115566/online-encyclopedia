package db

import (
"log"

"github.com/jmoiron/sqlx"
_ "github.com/lib/pq"
)

func Connect() *sqlx.DB {
dsn := "host=localhost port=5432 user=postgres password=postgres dbname=encyclopedia_db sslmode=disable"
database, err := sqlx.Connect("postgres", dsn)
if err != nil {
log.Fatalf("Database connection error: %v", err)
}
log.Println("Successfully connected to PostgreSQL!")
return database
}