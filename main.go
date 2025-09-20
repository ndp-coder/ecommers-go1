package main

import (
	"ecommers-site/controllers"
	"ecommers-site/database"
	"ecommers-site/middlewares"

	"github.com/gin-gonic/gin"
	"log"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	
	app := controllers.NewApplication(
		database.ProductData(database.Client, "Products"),
		database.UserData(database.Client, "Users"),
	)

	router := gin.New()
	router.Use(gin.Logger())

	
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to the E-commerce API",
		})
	})

	// this all are public routes
	router.POST("/users/signup", controllers.SigUp())
	router.POST("/users/login", controllers.Login())

	// this all are  private routes this must require token to access it goes to middleware first and then to the controllers 
	protected := router.Group("/")
	protected.Use(middlewares.Authenticate())
	{
		protected.GET("/addtocart", app.AddtoCart())
		protected.GET("/removeitem", app.RemoveItem())
		protected.GET("/cartcheckout", app.BuyFromCart())
		protected.GET("/instantbuy", app.InstantBuy())
	}

	log.Fatal(router.Run(":" + port))
}
