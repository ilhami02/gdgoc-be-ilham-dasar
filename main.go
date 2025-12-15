package main

import (
    "log"
    "os"
    
    "belajar-gin/config"      // Import buatan sendiri
    "belajar-gin/controllers" // Import buatan sendiri
    "belajar-gin/middleware"  // Import buatan sendiri

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // 1. Load Env
    if err := godotenv.Load(); err != nil {
        log.Fatal("Error loading .env file")
    }

    // 2. Konek Database
    config.ConnectDB()
    // defer config.DB.Close() // Opsional, biarkan tetap hidup
    // defer config.DB.Close()

    r := gin.Default()

    r.LoadHTMLGlob("views/*")
	r.GET("/view/users", controllers.UserPageHandler)

    // Routes
    api := r.Group("/api/v1")
    {
        api.POST("/register", controllers.RegisterHandler)
        api.POST("/login", controllers.LoginHandler)

        protected := api.Group("")
        protected.Use(middleware.AuthMiddleware())
        {
            protected.DELETE("/users", controllers.DeleteHandler)
            protected.PUT("/users/:id", controllers.UpdateHandler)
            // dst...
        }
    }

    r.Run(":" + os.Getenv("PORT"))
}