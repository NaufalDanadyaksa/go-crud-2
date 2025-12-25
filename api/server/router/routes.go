package router

import (
	 "github.com/gin-gonic/gin"
	 "localhost.com/go-crud-2/internal/app/go-crud-2/handlers"
)

func RegisterPublicEndpoints(router *gin.Engine, userHandlers *handlers.userHandlers)  {
	router.GET("/users", userHandlers.GetAllUsers)
	router.GET("/users/:id", userHandlers.GetUser)
	router.POST("/users", userHandlers.CreateUser)
	router.PUT("/users/:id", userHandlers.UpdateUser)
	router.DELETE("/users/:id", userHandlers.DeleteUser)
}