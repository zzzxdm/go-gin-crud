package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go-gin-crud/controllers"
	_ "go-gin-crud/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	defGroup := r.Group("/")
	{
		defGroup.GET("/hello", controllers.HelloWorld)
		defGroup.GET("/redis/set", controllers.RedisSet)
		defGroup.GET("/redis/get", controllers.RedisGet)
		defGroup.GET("/redis/del", controllers.RedisDel)
	}

	userGroup := r.Group("/users")
	{
		userGroup.GET("", controllers.GetUsers)
		userGroup.GET("/:id", controllers.GetUser)
		userGroup.POST("", controllers.CreateUser)
		userGroup.PUT("/:id", controllers.UpdateUser)
		userGroup.DELETE("/:id", controllers.DeleteUser)
	}

	return r
}
