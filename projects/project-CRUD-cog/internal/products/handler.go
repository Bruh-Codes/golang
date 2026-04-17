package product

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllProductsHandler(c *gin.Context) {
	products := getAllProducts()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": products,
	})
}

func GetProductHandler(c *gin.Context) {
	id := c.Param("id")

	product, error := getProduct(id)

	if error != nil {
		if errors.Is(error, ErrorProductDoesNotExist) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   ErrorProductDoesNotExist.Error(),
			})

		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, product)
}

func CreateProductHandler(c *gin.Context) {
	var p Product

	if err := c.BindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "bad request",
		})
		return
	}

	_, error := createProduct(p)

	if error != nil {
		if errors.Is(error, ErrorProductAlreadyExist) {
			c.JSON(http.StatusConflict, gin.H{
				"success": false,
				"error":   ErrorProductAlreadyExist.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": p,
	})
}

func UpdateProductHandler(c *gin.Context) {
	var b = Product{}

	if err := c.BindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "bad request",
		})

	}

	updatedProduct, error := updateProduct(b)

	if error != nil {
		if errors.Is(error, ErrorProductDoesNotExist) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   ErrorProductDoesNotExist.Error(),
			})

		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": updatedProduct,
	})
}

func DeleteProductHandler(c *gin.Context) {
	var id = c.Param("id")

	_, error := getProduct(id)

	if error != nil {
		if errors.Is(error, ErrorProductDoesNotExist) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   ErrorProductDoesNotExist.Error(),
			})

		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "internal server error",
			})
		}
		return
	}

	deleteProduct(id)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})

}
