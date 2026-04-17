package main

import (
	business "notes-api/internal/businesses"
	product "notes-api/internal/products"
	user "notes-api/internal/users"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/users", user.CreateUserHandler)
	r.GET("/users", user.GetUsersHandler)
	r.GET("/users/:id", user.GetUserHandler)
	r.DELETE("/users/:id", user.DeleteUserHandler)
	r.PUT("/users", user.UpdateUserHandler)

	r.GET("/business/:id", business.GetBusinessHandler)
	r.POST("/business", business.CreateBusinessHandler)
	r.PUT("/business", business.UpdateBusinessHandler)
	r.DELETE("/business/:id", business.DeleteBusinessHandler)

	r.GET("/products/v1", product.GetAllProductsHandler)
	r.GET("/products/v1/:id", product.GetProductHandler)
	r.POST("/products/v1", product.CreateProductHandler)
	r.PUT("/products/v1", product.UpdateProductHandler)
	r.DELETE("/products/v1/:id", product.DeleteProductHandler)

	r.Run(":8080")
}
