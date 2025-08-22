package main

import (
  "context"
  "log"
  "os"

  "github.com/gin-gonic/gin"
  "github.com/joho/godotenv"
  "github.com/sushantn16/runback-api/internal/db"
  "github.com/sushantn16/runback-api/internal/handlers"
)

func main() {
  _ = godotenv.Load()

  port := os.Getenv("PORT")
  if port == "" {
    port = "8080"
  }

  conn := db.Init()
  if conn != nil {
    defer conn.Close(context.Background()) // ✅ needs context
  }

  r := gin.Default()
  r.GET("/healthz", handlers.Health)

  log.Printf("listening on :%s", port)
  r.Run(":" + port)
}
