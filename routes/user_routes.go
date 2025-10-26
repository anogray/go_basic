package routes

import (
	"go_basic/controllers"
	"go_basic/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(r *gin.Engine) {
	// Public routes (non-authenticated)
	public := r.Group("/users")
	{
		public.POST("/", controllers.CreateUser)
		public.POST("/login", controllers.Login) // if you have a login route
	}

	// Protected routes (require JWT)
	protected := r.Group("/users")
	protected.Use(middlewares.AuthGuard())
	{
		protected.GET("/", controllers.GetProfile)
		protected.GET("/all", controllers.GetUsers)
		protected.GET("/:id", controllers.GetUserByID)
		protected.PUT("/:id", controllers.UpdateUser)
		protected.DELETE("/:id", controllers.DeleteUser)
	}
}
