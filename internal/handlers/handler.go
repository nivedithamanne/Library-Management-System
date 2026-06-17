package handlers

import (
	"net/http"
	"os"
	"time"

	"library-backend/internal/config"
	"library-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var secret = []byte("secret")

func RegisterUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 🔐 HASH PASSWORD HERE
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to hash password"})
		return
	}

	user.Password = string(hashed)

	// force role
	user.Role = "user"

	config.DB.Create(&user)

	c.JSON(200, gin.H{"message": "user created"})
}

// 🔐 LOGIN
func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	// 1️⃣ Bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// 2️⃣ Fetch user from DB
	var user models.User
	err := config.DB.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		c.JSON(401, gin.H{"error": "user not found"})
		return
	}

	// 3️⃣ Compare password (bcrypt)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(401, gin.H{"error": "invalid password"})
		return
	}

	// 4️⃣ Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(500, gin.H{"error": "could not generate token"})
		return
	}

	// 5️⃣ Return token
	c.JSON(200, gin.H{
		"token": tokenString,
	})
}

// 📚 CREATE BOOK (Admin)
func CreateBook(c *gin.Context) {
	role, _ := c.Get("role")

	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only admin allowed"})
		return
	}

	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&book)
	c.JSON(http.StatusOK, book)
}

// 📖 GET BOOKS
func GetBooks(c *gin.Context) {
	var books []models.Book
	config.DB.Find(&books)
	c.JSON(http.StatusOK, books)
}

// 🔄 ISSUE BOOK
func IssueBook(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		BookID uint `json:"book_id"`
	}

	// 1️⃣ Bind request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 2️⃣ 🔴 CHECK (ADD HERE)
	var existing models.Issue
	config.DB.Where("book_id = ? AND returned_at IS NULL", req.BookID).
		First(&existing)

	if existing.ID != 0 {
		c.JSON(400, gin.H{"error": "book already issued"})
		return
	}

	// 3️⃣ Create issue (only if not already issued)
	issue := models.Issue{
		UserID: userID.(uint),
		BookID: req.BookID,
	}

	config.DB.Create(&issue)

	c.JSON(200, gin.H{"message": "book issued"})
}

func ReturnBook(c *gin.Context) {
	var req struct {
		BookID uint `json:"book_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var issue models.Issue

	err := config.DB.Where("book_id = ? AND returned_at IS NULL", req.BookID).
		First(&issue).Error

	if err != nil {
		c.JSON(404, gin.H{"error": "book not issued"})
		return
	}

	now := time.Now()
	config.DB.Model(&issue).Update("returned_at", &now)

	c.JSON(200, gin.H{"message": "book returned"})
}
