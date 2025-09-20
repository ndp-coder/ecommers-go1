package controllers

import (
	"context"
	"ecommers-site/database"
	"errors"
	"log"
	"net/http"
	"time"
	"ecommers-site/model"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/bson" 

)

type Application struct {
	productCollection *mongo.Collection 
	userCollection *mongo.Collection
	
}

func NewApplication(productCollection , userCollection *mongo.Collection) *Application {
	return &Application{
		productCollection:  productCollection,
		userCollection: userCollection,
	}
}

func (app *Application) AddtoCart() gin.HandlerFunc{

	return  func (c *gin.Context)  {

		productQuryId := c.Query("id")
		if productQuryId != ""{
			log.Println("product is empty")
			_ = c.AbortWithError(http.StatusBadRequest , errors.New("product is empty"))
			return 
		}

		userQueryId := c.Query("userID")

		if userQueryId == " "{
				log.Panicln("user is empty")
				_ = c.AbortWithError(http.StatusBadRequest , errors.New("User is empty "))
				return  
		}

		productID , err := primitive.ObjectIDFromHex(productQuryId)

		if err != nil{
			log.Panicln(err)
			c.AbortWithError(http.StatusInternalServerError , err)
			return 
		}

		var ctx , cancel = context.WithTimeout(context.Background(), 10*time.Second)

		defer cancel()

		err = database.AddProductToCart( ctx , app.productCollection , app.userCollection ,productID , userQueryId)

		if err!=nil{
			c.IndentedJSON(http.StatusInternalServerError , err)
		}

		c.IndentedJSON(200 , "Success ")
		
	}


}

func (app *Application) RemoveItem() gin.HandlerFunc{

	return  func(c *gin.Context){

		productQuryId := c.Query("id")
		if productQuryId != "" {
			log.Println("product is empty")
			_ = c.AbortWithError(http.StatusBadRequest, errors.New("product is empty"))
			return
		}

		userQueryId := c.Query("userID")

		if userQueryId == ""{
				log.Panicln("user is empty")
				_ = c.AbortWithError(http.StatusBadRequest , errors.New("User is empty "))
				return  
		}

		productID , err := primitive.ObjectIDFromHex(productQuryId)

		if err != nil{
			log.Panicln(err)
			c.AbortWithError(http.StatusInternalServerError, err)
			return 
		}

		var ctx , cancel = context.WithTimeout(context.Background(), 10*time.Second)

		defer cancel()
		err = database.RemoveCartItem(ctx , app.productCollection , app.userCollection ,productID , userQueryId)

		if err!=nil{
			c.IndentedJSON(http.StatusInternalServerError , err)
		}

		c.IndentedJSON(200 , "Success ")

	}

}

func GetItemFromCart() gin.HandlerFunc{

	return func(c *gin.Context){
		user_id := c.Query("id")

		if user_id == "" {
			c.Header("content-type", "application/json")
			c.JSON(http.StatusNotFound, gin.H{"error": "Invalid id"})
			c.Abort()
			return
		}

		usert_id, _ := primitive.ObjectIDFromHex(user_id)

		var ctx , cancel = context.WithTimeout(context.Background(), 100*time.Second)

		defer cancel()

		var filledCart model.User

		err := UserCollection.FindOne(ctx , bson.D{primitive.E{Key:"_id",Value :usert_id}}).Decode(&filledCart)

		if err != nil{
			log.Panicln(err)
			c.IndentedJSON(500 , "Not found")
			return 
		}

		filter_match := bson.D{{Key:"$match",Value : bson.D{primitive.E{Key : "_id",Value : usert_id}}}}
		unwind  :=  bson.D{{Key:"$unwind", Value : bson.D{primitive.E{Key:"path",Value:"$usercart"}}}}
		grouping  := bson.D{{Key:"$group",Value : bson.D{primitive.E{Key:"_id",Value:"$_id"} , {Key : "total" , Value : bson.D{primitive.E{Key:"$sum",Value:"$usercart.price"}}}}}}

		pointCursor , err := UserCollection.Aggregate(ctx , mongo.Pipeline{filter_match , unwind , grouping})

		if err != nil{
			log.Panicln(err)
		}
		var listing []bson.M 
		if err = pointCursor.All(ctx , &listing) ; err != nil{
			log.Panicln(err)
			c.AbortWithStatus(http.StatusInternalServerError)

		}
		for _ , json := range listing {
			c.IndentedJSON(200 , json["total"])
			c.IndentedJSON(200 , filledCart.UserCart)
		}
		ctx.Done()
	}

}

func (app *Application) BuyFromCart() gin.HandlerFunc{

	return func (c *gin.Context){
		userQueryId := c.Query("userID")

		if userQueryId == " "{
				log.Panicln("user is empty")
				_ = c.AbortWithError(http.StatusBadRequest , errors.New("User is empty "))
				return  
		}

		var ctx , cancel = context.WithTimeout(context.Background() , 100*time.Second)

		defer cancel()

		err := database.BuyItemFromCart(ctx , app.userCollection, userQueryId)

		if err!=nil{
			c.IndentedJSON(http.StatusInternalServerError , err)
		}

		c.IndentedJSON(200 , "Success ")

	}


}

func (app *Application) InstantBuy() gin.HandlerFunc{

	return func(c *gin.Context){
		productQuryId := c.Query("id")
		if productQuryId != ""{
			log.Println("product is empty")
			_ = c.AbortWithError(http.StatusBadRequest , errors.New("product is empty"))
			return 
		}

		userQueryId := c.Query("userID")

		if userQueryId == " "{
				log.Panicln("user is empty")
				_ = c.AbortWithError(http.StatusBadRequest , errors.New("User is empty "))
				return  
		}

		productID , err := primitive.ObjectIDFromHex(productQuryId)

		if err != nil{
			log.Panicln(err)
			c.AbortWithError(http.StatusInternalServerError, err)
			return 
		}

		var ctx , cancel = context.WithTimeout(context.Background(), 10*time.Second)

		defer cancel()

		err = database.InstantBuy(ctx , app.productCollection , app.userCollection ,productID , userQueryId)

		if err!=nil{
			c.IndentedJSON(http.StatusInternalServerError , err)
		}

		c.IndentedJSON(200 , "Success ")
	}


	
}