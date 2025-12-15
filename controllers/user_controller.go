package controllers

import (
	// "net/http"
	"belajar-gin/config"
	"belajar-gin/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func UserPageHandler(c *gin.Context) {
	var users []models.User

	config.DB.Find(&users)

	c.HTML(200, "index.html", gin.H{
		"users": users,
		"total": len(users),
	})
}

func UpdateHandler(c *gin.Context) {
	id := c.Param("id")
	var input models.UpdateInput
	
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User tidak ditemukan"})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	
	config.DB.Model(&user).Updates(models.User{
		Username: input.Username,
		Password: string(hashedPassword),
	})

	c.JSON(200, gin.H{"message": "Berhasil update", "data": user})
}

func DeleteHandler(c *gin.Context) {
	var input models.DeleteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result := config.DB.Where("username = ?", input.Username).Delete(&models.User{})

	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"message": "User tidak ditemukan"})
		return
	}

	c.JSON(200, gin.H{"message": "User berhasil dihapus"})
}