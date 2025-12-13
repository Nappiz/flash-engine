package handlers

import (
	"net/http"
	"os"

	"github.com/Nappiz/flash-engine/internal/repository"
	"github.com/Nappiz/flash-engine/internal/utils"
	"github.com/gin-gonic/gin"
)

type AuthInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func Register(c *gin.Context) {
	var input AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPwd, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hash password"})
		return
	}

	query := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`
	var userID int64
	db := repository.GetDB()
	err = db.QueryRow(query, input.Name, input.Email, hashedPwd).Scan(&userID)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email mungkin sudah terdaftar"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User berhasil dibuat", "user_id": userID})
}

func Login(c *gin.Context) {
	var input AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input salah"})
		return
	}

	db := repository.GetDB()

	var dbID int64
	var dbPassword string

	query := `SELECT id, password FROM users WHERE email = $1`
	err := db.QueryRow(query, input.Email).Scan(&dbID, &dbPassword)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau password salah"})
		return
	}

	if !utils.CheckPassword(input.Password, dbPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau password salah"})
		return
	}

	secret := os.Getenv("JWT_SECRET")
	token, err := utils.GenerateToken(dbID, secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal bikin token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
