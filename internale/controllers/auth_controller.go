// internale/controllers/auth_controller.go
//
// ─────────────────────────────────────────────────────────────────────────────
//  LIBRA — Auth Controller
//
//  Handlers:
//    Register  →  POST   /api/auth/register
//    Login     →  POST   /api/auth/login
//    Logout    →  POST   /api/auth/logout    (requires Auth)
//    Me        →  GET    /api/users/me       (requires Auth)
//    UpdateMe  →  PUT    /api/users/me       (requires Auth)
// ─────────────────────────────────────────────────────────────────────────────

package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"LibraBackend/internale/database"
	"LibraBackend/internale/models"
	"LibraBackend/internale/utils"
)

// ── Request / Response structs ────────────────────────────────────────────────

type RegisterRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=100"`
	Email    string `json:"email"     binding:"required,email"`
	Phone    string `json:"phone"     binding:"required,min=6,max=20"`
	Birthday string `json:"birthday"  binding:"required"` // "YYYY-MM-DD"
	Password string `json:"password"  binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateMeRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
	Birthday string `json:"birthday"` // "YYYY-MM-DD"
}

type AuthResponse struct {
	AccessToken string      `json:"access_token"`
	User        models.User `json:"user"`
}

// ── Register ──────────────────────────────────────────────────────────────────
// POST /api/auth/register
//
// Request body:
//
//	{ "full_name": "Youssef Benmoussa", "email": "y@b.com",
//	  "phone": "+212600000000", "birthday": "1998-05-14", "password": "secret123" }
//
// Response 201:
//
//	{ "access_token": "<jwt>", "user": { ...user fields... } }
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	// Check email uniqueness
	var existing models.User
	if result := database.DB.Where("email = ?", req.Email).First(&existing); result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "An account with this email already exists"})
		return
	}

	// Parse birthday
	birthday, err := time.Parse("2006-01-02", req.Birthday)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "birthday must be in YYYY-MM-DD format"})
		return
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	// Build user
	user := models.User{
		IDUser:       uuid.New(),
		FullName:     req.FullName,
		Email:        req.Email,
		Phone:        req.Phone,
		Birthday:     birthday,
		PasswordHash: string(hash),
		Status:       "active",
		CreatedAt:    time.Now(),
	}

	if result := database.DB.Create(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
		return
	}

	// Generate JWT
	token, err := utils.GenerateToken(user.IDUser, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, AuthResponse{
		AccessToken: token,
		User:        user,
	})
}

// ── Login ─────────────────────────────────────────────────────────────────────
// POST /api/auth/login
//
// Request body:
//
//	{ "email": "y@b.com", "password": "secret123" }
//
// Response 200:
//
//	{ "access_token": "<jwt>", "user": { ...user fields... } }
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	// Find user by email
	var user models.User
	if result := database.DB.Where("email = ?", req.Email).First(&user); result.Error != nil {
		// Generic message — do not reveal whether email exists
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT
	token, err := utils.GenerateToken(user.IDUser, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		AccessToken: token,
		User:        user,
	})
}

// ── Logout ────────────────────────────────────────────────────────────────────
// POST /api/auth/logout    [requires Authorization: Bearer <token>]
//
// JWTs are stateless; the client simply discards the token.
// If you need server-side invalidation, add a token blacklist table.
//
// Response 200:  { "message": "Logged out successfully" }
func Logout(c *gin.Context) {
	// Currently stateless — client deletes the token.
	// TODO: If a blacklist table is added, insert jti here.
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// ── Me ────────────────────────────────────────────────────────────────────────
// GET /api/users/me    [requires Authorization: Bearer <token>]
//
// Response 200:  { ...user fields... }
func Me(c *gin.Context) {
	userID, _ := c.Get("userID")

	var user models.User
	if result := database.DB.Where("id_user = ?", userID).First(&user); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// ── UpdateMe ──────────────────────────────────────────────────────────────────
// PUT /api/users/me    [requires Authorization: Bearer <token>]
//
// Request body (all fields optional):
//
//	{ "full_name": "...", "phone": "...", "birthday": "YYYY-MM-DD" }
//
// Response 200:  { ...updated user fields... }
func UpdateMe(c *gin.Context) {
	userID, _ := c.Get("userID")

	var user models.User
	if result := database.DB.Where("id_user = ?", userID).First(&user); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var req UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	// Apply only provided fields
	updates := map[string]interface{}{}

	if req.FullName != "" {
		updates["full_name"] = req.FullName
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Birthday != "" {
		birthday, err := time.Parse("2006-01-02", req.Birthday)
		if err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "birthday must be in YYYY-MM-DD format"})
			return
		}
		updates["birthday"] = birthday
	}

	if len(updates) > 0 {
		database.DB.Model(&user).Updates(updates)
	}

	// Return fresh record
	database.DB.Where("id_user = ?", userID).First(&user)
	c.JSON(http.StatusOK, user)
}
