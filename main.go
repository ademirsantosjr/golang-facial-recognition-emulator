package main

import (
	"database/sql"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"

	_ "controlid-api/docs"
)

// @title ControlID API
// @version 1.0
// @description Emulator API for ControlID access control devices
// @host localhost:8080
// @BasePath /

type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Session string `json:"session"`
}

type Session struct {
	ID        int64
	Session   string
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

type ObjectRequest struct {
	Object string      `json:"object" binding:"required"`
	Values interface{} `json:"values"`
	Where  interface{} `json:"where"`
}

type UserObject struct {
	ID             int64  `json:"id"`
	Registration   string `json:"registration"`
	Name           string `json:"name"`
	Password       string `json:"password,omitempty"`
	Salt           string `json:"salt,omitempty"`
	UserTypeID     int64  `json:"user_type_id"`
	BeginTime      int64  `json:"begin_time"`
	EndTime        int64  `json:"end_time"`
	ImageTimestamp int64  `json:"image_timestamp"`
	LastAccess     int64  `json:"last_access"`
}

type CreateUserRequest struct {
	Object string            `json:"object" binding:"required"`
	Values []CreateUserValue `json:"values"`
}

type CreateUserValue struct {
	ID             int64  `json:"id,omitempty"`
	Name           string `json:"name"`
	Registration   string `json:"registration"`
	Password       string `json:"password,omitempty"`
	Salt           string `json:"salt,omitempty"`
	UserTypeID     int64  `json:"user_type_id,omitempty"`
	BeginTime      int64  `json:"begin_time,omitempty"`
	EndTime        int64  `json:"end_time,omitempty"`
	ImageTimestamp int64  `json:"image_timestamp,omitempty"`
	LastAccess     int64  `json:"last_access,omitempty"`
}

type CreateUserResponse struct {
	IDs []int64 `json:"ids"`
}

// LoadUserRequest represents a request to load objects
// @Description Request to load objects - object field accepts: users, groups
type LoadUserRequest struct {
	// Object type to load (users, groups)
	Object string `json:"object" binding:"required"`
}

type LoadUserResponse struct {
	Users []UserObject `json:"users"`
}

var db *sql.DB

const sessionDuration = 15 * time.Minute

func main() {
	var dbPath string
	var port string
	var deviceID string
	flag.StringVar(&dbPath, "db", "./controlid.db", "Database file path")
	flag.StringVar(&port, "port", "8080", "Server port")
	flag.StringVar(&deviceID, "device", "device001", "Device identifier")
	flag.Parse()

	fmt.Printf("Starting device: %s\n", deviceID)

	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	initDB()

	r := gin.Default()

	r.Use(latencyMiddleware())

	r.POST("/login.fcgi", loginHandler)

	r.POST("/create_objects.fcgi", requireSession, createObjectsHandler)
	r.POST("/load_objects.fcgi", requireSession, loadObjectsHandler)

	r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":" + port)
}

func latencyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		time.Sleep(3 * time.Second)
		c.Next()
	}
}

func initDB() {
	db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		login TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session TEXT UNIQUE NOT NULL,
		user_id INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		FOREIGN KEY(user_id) REFERENCES users(id)
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS object_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		registration TEXT NOT NULL,
		name TEXT NOT NULL,
		password TEXT,
		salt TEXT,
		user_type_id INTEGER DEFAULT 0,
		begin_time INTEGER DEFAULT 0,
		end_time INTEGER DEFAULT 0,
		image_timestamp INTEGER DEFAULT 0,
		last_access INTEGER DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE login = 'admin'").Scan(&count)
	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
		db.Exec("INSERT INTO users (login, password) VALUES (?, ?)", "admin", string(hash))
	}
}

// @Summary Login
// @Description Authenticate and get session
// @Tags Session
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Credentials"
// @Success 200 {object} LoginResponse
// @Router /login.fcgi [post]
func loginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var userID int64
	var storedPassword string
	err := db.QueryRow("SELECT id, password FROM users WHERE login = ?", req.Login).Scan(&userID, &storedPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	session := generateSession()
	expiresAt := time.Now().Add(sessionDuration)

	db.Exec("INSERT INTO sessions (session, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		session, userID, time.Now(), expiresAt)

	go cleanupExpiredSessions()

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, LoginResponse{Session: session})
}

func generateSession() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := make([]byte, 24)
	for i := range result {
		result[i] = chars[r.Intn(len(chars))]
	}
	return string(result)
}

func cleanupExpiredSessions() {
	time.Sleep(1 * time.Minute)
	db.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
	fmt.Println("Expired sessions cleaned up")
}

func requireSession(c *gin.Context) {
	session := c.Query("session")
	if session == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
		c.Abort()
		return
	}

	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE session = ? AND expires_at > ?)", session, time.Now()).Scan(&exists)
	if err != nil || !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
		c.Abort()
		return
	}

	c.Next()
}

// @Summary Create Objects
// @Description Create users in the system
// @Tags Users
// @Accept json
// @Produce json
// @Param session query string true "Session ID"
// @Param request body CreateUserRequest true "Object request"
// @Success 200 {object} CreateUserResponse
// @Router /create_objects.fcgi [post]
func createObjectsHandler(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Object != "users" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported object type"})
		return
	}

	now := time.Now().Format(time.RFC3339)
	var createdIDs []int64

	for _, v := range req.Values {
		var result sql.Result
		var err error

		if v.ID > 0 {
			result, err = db.Exec(
				"INSERT INTO object_users (id, registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
				v.ID, v.Registration, v.Name, v.Password, v.Salt, v.UserTypeID, v.BeginTime, v.EndTime, v.ImageTimestamp, v.LastAccess, now, now,
			)
		} else {
			result, err = db.Exec(
				"INSERT INTO object_users (registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
				v.Registration, v.Name, v.Password, v.Salt, v.UserTypeID, v.BeginTime, v.EndTime, v.ImageTimestamp, v.LastAccess, now, now,
			)
		}
		if err != nil {
			continue
		}

		id, _ := result.LastInsertId()
		createdIDs = append(createdIDs, id)
	}

	c.JSON(http.StatusOK, gin.H{"ids": createdIDs})
}

// @Summary Load Objects
// @Description Load objects from the system (e.g., users, groups)
// @Tags Objects
// @Accept json
// @Produce json
// @Param session query string true "Session ID"
// @Param request body LoadUserRequest true "Object request"
// @Success 200 {object} LoadUserResponse
// @Router /load_objects.fcgi [post]
func loadObjectsHandler(c *gin.Context) {
	var req ObjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Object != "users" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported object type"})
		return
	}

	rows, err := db.Query("SELECT id, registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access FROM object_users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []UserObject
	for rows.Next() {
		var user UserObject
		var registration, password, salt sql.NullString
		if err := rows.Scan(&user.ID, &registration, &user.Name, &password, &salt, &user.UserTypeID, &user.BeginTime, &user.EndTime, &user.ImageTimestamp, &user.LastAccess); err != nil {
			continue
		}
		user.Registration = registration.String
		user.Password = password.String
		user.Salt = salt.String
		users = append(users, user)
	}

	if users == nil {
		users = []UserObject{}
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}
