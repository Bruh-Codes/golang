package business

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateBusinessHandler(c *gin.Context) {
	var b Business

	if err := c.BindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return

	}
	newBusiness, error := createBusiness(b)

	if error != nil {
		if errors.Is(error, ErrorBusinessAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{
				"error": ErrorBusinessAlreadyExists.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, newBusiness)

}

func UpdateBusinessHandler(c *gin.Context) {
	var b Business

	if err := c.ShouldBind(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return

	}

	business, error := updateBusiness(b)

	if error != nil {
		if errors.Is(error, ErrorBusinessDoesNotExist) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": ErrorBusinessDoesNotExist.Error(),
			})

		}
		return

	}

	c.JSON(http.StatusOK, business)

}

func GetBusinessHandler(c *gin.Context) {
	id := c.Param("id")
	business, error := getBusiness(id)

	if error != nil {
		if errors.Is(error, ErrorBusinessDoesNotExist) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": ErrorBusinessDoesNotExist.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, business)

}

func DeleteBusinessHandler(c *gin.Context) {

	id := c.Param("id")

	_, error := getBusiness(id)

	if error != nil {
		if errors.Is(error, ErrorBusinessDoesNotExist) {
			c.JSON(http.StatusConflict, gin.H{
				"error": ErrorBusinessDoesNotExist.Error(),
			})

		}
		return
	}

	deleteBusiness(id)

	c.JSON(http.StatusOK, gin.H{
		"success": "business was deleted successfully",
	})

}
