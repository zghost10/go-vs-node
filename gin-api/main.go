package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var dbPool *pgxpool.Pool

func main() {
	// Initialize database connection
	var err error
	dbPool, err = initDB()
	if err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
		log.Println("Database endpoints will not work, but other endpoints will function.")
	} else {
		defer dbPool.Close()
		log.Println("PostgreSQL connected successfully")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Original endpoints
	r.GET("/health", healthHandler)
	r.GET("/json", jsonHandler)
	r.POST("/json", parseJsonHandler)
	r.GET("/hash/:text", hashHandler)
	r.GET("/io/delay/:ms", ioDelayHandler)
	r.GET("/fibonacci/:n", fibonacciHandler)
	r.GET("/memory", memoryHandler)
	r.GET("/stats", statsHandler)

	// Database endpoints
	r.GET("/db/user/:id", dbGetUserHandler)
	r.GET("/db/users", dbGetUsersHandler)
	r.GET("/db/users/active", dbGetActiveUsersHandler)
	r.POST("/db/event", dbInsertEventHandler)
	r.GET("/db/stats", dbStatsHandler)
	r.POST("/db/transaction", dbTransactionHandler)

	fmt.Println("Gin API running on http://localhost:8080")
	log.Fatal(r.Run(":8080"))
}

func initDB() (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig("postgres://benchmark:benchmark123@localhost:5432/benchmark?pool_max_conns=20")
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}

	// Test connection
	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return pool, nil
}

// ============ ORIGINAL HANDLERS ============

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().UnixMilli(),
	})
}

type DataItem struct {
	ID       int      `json:"id"`
	UUID     string   `json:"uuid"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	IsActive bool     `json:"isActive"`
	Score    float64  `json:"score"`
	Tags     []string `json:"tags"`
	Metadata struct {
		CreatedAt string `json:"createdAt"`
		UpdatedAt string `json:"updatedAt"`
		Version   int    `json:"version"`
	} `json:"metadata"`
}

func jsonHandler(c *gin.Context) {
	count := 100
	data := make([]DataItem, count)
	now := time.Now().Format(time.RFC3339)

	for i := 0; i < count; i++ {
		data[i] = DataItem{
			ID:       i,
			UUID:     fmt.Sprintf("uuid-%d-%d", i, time.Now().UnixMilli()),
			Name:     fmt.Sprintf("User %d", i),
			Email:    fmt.Sprintf("user%d@example.com", i),
			IsActive: i%2 == 0,
			Score:    rand.Float64() * 100,
			Tags:     []string{"tag1", "tag2", "tag3"},
		}
		data[i].Metadata.CreatedAt = now
		data[i].Metadata.UpdatedAt = now
		data[i].Metadata.Version = 1
	}

	c.JSON(http.StatusOK, gin.H{
		"count": count,
		"data":  data,
	})
}

func parseJsonHandler(c *gin.Context) {
	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"received": true,
		"size":     len(fmt.Sprintf("%v", data)),
		"keys":     len(data),
	})
}

func hashHandler(c *gin.Context) {
	text := c.Param("text")
	rounds := 10

	hash, err := bcrypt.GenerateFromPassword([]byte(text), rounds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"original": text,
		"hash":     string(hash),
		"rounds":   rounds,
	})
}

func ioDelayHandler(c *gin.Context) {
	msStr := c.Param("ms")
	ms, err := strconv.Atoi(msStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ms parameter"})
		return
	}

	if ms > 5000 {
		ms = 5000
	}

	time.Sleep(time.Duration(ms) * time.Millisecond)

	c.JSON(http.StatusOK, gin.H{
		"delayed":   ms,
		"timestamp": time.Now().UnixMilli(),
	})
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func fibonacciHandler(c *gin.Context) {
	nStr := c.Param("n")
	n, err := strconv.Atoi(nStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid n parameter"})
		return
	}

	if n > 40 {
		n = 40
	}

	result := fibonacci(n)

	c.JSON(http.StatusOK, gin.H{
		"n":      n,
		"result": result,
	})
}

func memoryHandler(c *gin.Context) {
	size := 1024 * 1024
	buffer := strings.Repeat("x", size)

	c.JSON(http.StatusOK, gin.H{
		"allocated": size,
		"preview":   buffer[:100],
		"unit":      "bytes",
	})
}

func statsHandler(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	c.JSON(http.StatusOK, gin.H{
		"rss":       m.Sys / 1024 / 1024,
		"heapTotal": m.HeapSys / 1024 / 1024,
		"heapUsed":  m.HeapAlloc / 1024 / 1024,
		"unit":      "MB",
	})
}

// ============ DATABASE HANDLERS ============

type User struct {
	ID        int       `json:"id"`
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Score     float64   `json:"score"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

func dbGetUserHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var user User
	err = dbPool.QueryRow(context.Background(),
		"SELECT id, uuid, name, email, score, is_active, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Score, &user.IsActive, &user.CreatedAt)

	if err == pgx.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func dbGetUsersHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	limit := 10
	offset := 0
	if l := c.Query("limit"); l != "" {
		limit, _ = strconv.Atoi(l)
	}
	if o := c.Query("offset"); o != "" {
		offset, _ = strconv.Atoi(o)
	}

	rows, err := dbPool.Query(context.Background(),
		"SELECT id, uuid, name, email, score, is_active FROM users ORDER BY id LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Score, &user.IsActive)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, users)
}

func dbGetActiveUsersHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	rows, err := dbPool.Query(context.Background(),
		"SELECT id, uuid, name, email, score FROM users WHERE is_active = true LIMIT 100",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Score)
		if err != nil {
			continue
		}
		user.IsActive = true
		users = append(users, user)
	}

	c.JSON(http.StatusOK, users)
}

type EventInput struct {
	EventType string                 `json:"eventType"`
	Payload   map[string]interface{} `json:"payload"`
}

func dbInsertEventHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	var input EventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var id int
	var createdAt time.Time
	err := dbPool.QueryRow(context.Background(),
		"INSERT INTO events (event_type, payload) VALUES ($1, $2) RETURNING id, created_at",
		input.EventType, input.Payload,
	).Scan(&id, &createdAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        id,
		"createdAt": createdAt,
	})
}

func dbStatsHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	var totalUsers, activeUsers int64
	var avgScore, maxScore float64

	err := dbPool.QueryRow(context.Background(), `
		SELECT 
			COUNT(*),
			COUNT(*) FILTER (WHERE is_active = true),
			COALESCE(AVG(score), 0),
			COALESCE(MAX(score), 0)
		FROM users
	`).Scan(&totalUsers, &activeUsers, &avgScore, &maxScore)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_users":  totalUsers,
		"active_users": activeUsers,
		"avg_score":    avgScore,
		"max_score":    maxScore,
	})
}

func dbTransactionHandler(c *gin.Context) {
	if dbPool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database not connected"})
		return
	}

	tx, err := dbPool.Begin(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback(context.Background())

	// Insert event
	var insertedId int
	err = tx.QueryRow(context.Background(),
		"INSERT INTO events (event_type, payload) VALUES ($1, $2) RETURNING id",
		"transaction_test", map[string]interface{}{"timestamp": time.Now().UnixMilli()},
	).Scan(&insertedId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Read to verify
	var count int64
	err = tx.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM events WHERE event_type = $1",
		"transaction_test",
	).Scan(&count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = tx.Commit(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"insertedId":  insertedId,
		"totalEvents": count,
	})
}
