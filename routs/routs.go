package routs

import (
	// "ecommers-site"

	"github.com/gin-gonic/gin"
	"ecommers-site/controllers"
)

func userRouts(inCommingRouts *gin.Engine){

	inCommingRouts.POST("users/signup" , controllers.SigUp())
	inCommingRouts.POST("users/sigin" , controllers.Login())
	inCommingRouts.GET("/users/productview", controllers.SearchProduct())
	inCommingRouts.GET("/users/search" , controllers.SearchProductByQuery())

}