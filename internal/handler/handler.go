package handler

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"controlid-api/internal/db"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const sessionDuration = 15 * time.Minute

type Handler struct {
	db      *db.DB
	latency time.Duration
}

func New(router *gin.Engine, database *db.DB, latency time.Duration) {
	h := &Handler{db: database, latency: latency}

	router.POST("/login.fcgi", h.Login)

	router.POST("/create_objects.fcgi", h.RequireSession, h.CreateObjects)
	router.POST("/load_objects.fcgi", h.RequireSession, h.LoadObjects)

	go h.cleanupExpiredSessions(context.Background())
}

type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Session string `json:"session"`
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

type LoadUserRequest struct {
	Object string `json:"object" binding:"required"`
}

// @Summary Login
// @Description Authenticate and get session
// @Tags Session
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Credentials"
// @Success 200 {object} LoginResponse
// @Router /login.fcgi [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var userID int64
	var storedPassword string
	err := h.db.QueryRow("SELECT id, password FROM users WHERE login = ?", req.Login).Scan(&userID, &storedPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	session := h.generateSession()
	expiresAt := time.Now().Add(sessionDuration)

	_, err = h.db.Exec("INSERT INTO sessions (session, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		session, userID, time.Now(), expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create session"})
		return
	}

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, LoginResponse{Session: session})
}

func (h *Handler) generateSession() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := make([]byte, 24)
	for i := range result {
		result[i] = chars[r.Intn(len(chars))]
	}
	return string(result)
}

func (h *Handler) cleanupExpiredSessions(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.db.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
		}
	}
}

func (h *Handler) RequireSession(c *gin.Context) {
	session := c.Query("session")
	if session == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
		c.Abort()
		return
	}

	var exists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE session = ? AND expires_at > ?)", session, time.Now()).Scan(&exists)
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
// @Success 200 {object} map[string][]int64
// @Router /create_objects.fcgi [post]
func (h *Handler) CreateObjects(c *gin.Context) {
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
			result, err = h.db.Exec(
				"INSERT INTO object_users (id, registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
				v.ID, v.Registration, v.Name, v.Password, v.Salt, v.UserTypeID, v.BeginTime, v.EndTime, v.ImageTimestamp, v.LastAccess, now, now,
			)
		} else {
			result, err = h.db.Exec(
				"INSERT INTO object_users (registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
				v.Registration, v.Name, v.Password, v.Salt, v.UserTypeID, v.BeginTime, v.EndTime, v.ImageTimestamp, v.LastAccess, now, now,
			)
		}
		if err != nil {
			fmt.Printf("error creating user: %v\n", err)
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
// @Success 200 {object} map[string][]UserObject
// @Router /load_objects.fcgi [post]
func (h *Handler) LoadObjects(c *gin.Context) {
	var req LoadUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Object != "users" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported object type"})
		return
	}

	rows, err := h.db.Query("SELECT id, registration, name, password, salt, user_type_id, begin_time, end_time, image_timestamp, last_access FROM object_users")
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
