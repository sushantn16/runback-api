package db

import (
  "context"
  "log"
  "os"

  "github.com/jackc/pgx/v5"
)

func Init() *pgx.Conn {
  url := os.Getenv("DATABASE_URL")
  if url == "" {
    log.Println("DATABASE_URL not set, skipping DB connect")
    return nil
  }

  conn, err := pgx.Connect(context.Background(), url)
  if err != nil {
    log.Fatalf("Unable to connect to database: %v", err)
  }

  log.Println("Connected to Postgres")
  return conn
}
