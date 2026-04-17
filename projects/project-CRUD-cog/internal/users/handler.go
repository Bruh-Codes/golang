package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateUserHandler(c *gin.Context) {
	var u User

	if err := c.BindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	createUser(u)

	c.JSON(http.StatusOK, u)
}

func GetUsersHandler(c *gin.Context) {
	c.JSON(http.StatusOK, getAllUser())
}

func GetUserHandler(c *gin.Context) {
	id := c.Param("id")

	u, ok := getUserById(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user was not found",
		})
		return

	}
	c.JSON(http.StatusOK, u)

}

func DeleteUserHandler(c *gin.Context) {
	id := c.Param("id")

	u, ok := getUserById(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user was not found",
		})

	}

	deleteUser(u.Id)

	c.JSON(http.StatusOK, u)

}

func UpdateUserHandler(c *gin.Context) {
	id := c.Param("id")
	var input User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	updated, ok := updateUser(id, input)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user was not found",
		})
		return

	}

	c.JSON(http.StatusOK, updated)

}
