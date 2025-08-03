package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

var users = map[string]User{}

func main() {
	r := gin.Default()
	r.GET("/users", func(c *gin.Context) {
		c.JSON(http.StatusOK, users)
	})
	r.POST("/users/:username", func(c *gin.Context) {
		username := c.Param("username")
		var user User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		users[username] = user
		c.JSON(http.StatusCreated, gin.H{"Message": "New User", "data": user})
	})
	r.Run(":8080")
}
