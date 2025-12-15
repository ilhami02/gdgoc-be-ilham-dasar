package controllers

import (
	// "net/http"
	"belajar-gin/config"
	"belajar-gin/models"
	"belajar-gin/middleware"

	"golang.org/x/crypto/bcrypt"
	"github.com/gin-gonic/gin"
)

func RegisterHandler(c *gin.Context) {
	var input models.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)

	user := models.User{
		Username: input.Username,
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal simpan user/Username sudah dipakai"})
		return
	}

	c.JSON(200, gin.H{"status": "Berhasil", "username": user.Username})
}

func LoginHandler(c *gin.Context) {
	var input models.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var user models.User

	if err := config.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"message": "Username atau Password salah!"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(401, gin.H{"message": "Password salah!"})
		return
	}

	token, _ := middleware.GenerateToken(user.Username)

	c.JSON(200, gin.H{
		"token":   token,
		"user_id": user.ID,
	})
}