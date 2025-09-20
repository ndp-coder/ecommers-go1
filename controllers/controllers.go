package controllers

import (
	"context"
	"ecommers-site/database"
	"ecommers-site/model"
	

	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	generate "ecommers-site/tokens"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)
	// user collection from database package  it helps to connect to the database and get the collection and do the operation on it
	var UserCollection  *mongo.Collection = database.UserData(database.Client , "Users")  
	var ProductCollection *mongo.Collection= database.ProductData(database.Client , "Products")
	var Validate  = validator.New()



	// function to hash the password hear pass gets into code form
func HashPAssword(password string) string {

bytes , err := 	bcrypt.GenerateFromPassword([]byte(password),14)
if err!=nil{
	log.Panic(err)
	
}

return string(bytes)
}

func VerifyPassword(userPassword string, givenPassword string)(bool , string){

	err:=bcrypt.CompareHashAndPassword([]byte(givenPassword),[]byte(userPassword))
	valid := true 
	msg := ""
	if err!= nil{
			msg = "Password is incorrect"
			valid = false

	}
	return valid , msg 

}

func SigUp() gin.HandlerFunc {
	
	return func(c *gin.Context){
		 c.JSON(200, gin.H{
        "message": "Welcome to the E-commerce API",
    		})
		
		var ctx , cancle = context.WithTimeout(context.Background() , 100* time.Second)
		
		defer cancle()

		var user model.User

		if err := c.BindJSON(&user) ; err != nil{
			c.JSON(http.StatusBadRequest , gin.H{"error" : err.Error()})
			return 
		}

		validationErr := Validate.Struct(user)

		if validationErr != nil {
			c.JSON(http.StatusBadRequest , gin.H{"error " : validationErr})
			return 
		}

		count , err := UserCollection.CountDocuments(ctx , bson.M{"email": user.Email})

		if err != nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError , gin.H{"error": err})
			return
		}
		if count > 0{

			c.JSON(http.StatusBadRequest , gin.H{"error:": "User already exists "})
			return 
		}

		count , err = UserCollection.CountDocuments(ctx , bson.M{"Phone": user.Phone})

	

		if err != nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError , gin.H{"error": err})
			return 
		}

		if count > 0{
			c.JSON(http.StatusBadRequest , gin.H{"error":"phone number already exists"})
			return 
		}

		password := HashPAssword(*user.Password)

		user.Password = &password

		user.Created_At , _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

		user.Updated_At , _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

		user.ID  = primitive.NewObjectID()

		
		idStr := user.ID.Hex()
		user.User_ID = &idStr 

		

		token , refreash_token , _ := generate.TokenGenerate(*user.Email , *user.First_Name , *user.Last_Name , *user.User_ID )

		user.Token = &token 

		user.Referesh_Token  = &refreash_token 

		user.UserCart  = make([]model.ProductUser, 0)

		user.Address_Details = make([]model.Address,0 )

		user.Order_Status  = make([]model.Order, 0)

		_,insertErr := UserCollection.InsertOne(ctx , user)

		if insertErr!= nil{
			c.JSON(http.StatusInternalServerError , gin.H{"error":"the user didnt created "})
			return 
		}


		c.JSON(http.StatusCreated , gin.H{"Successfully user sigin" : ""})
	}
}

func Login() gin.HandlerFunc{

	return func(c*gin.Context){
		var ctx , cancel = context.WithTimeout(context.Background() , 100*time.Second) 

		var user model.User
		var founduser model.User

		if err:= c.	BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest , gin.H{"error": err })
			return  
		}

		err := UserCollection.FindOne(ctx , bson.M{"email": user.Email}).Decode(&founduser)
		defer cancel()

		if err != nil{
			c.JSON(http.StatusInternalServerError , gin.H{"error": "login or password incorrect"})
			return
		}
		 passwordIsValid , msg :=  VerifyPassword(*user.Password , *founduser.Password)

		 defer cancel()

		 if !passwordIsValid {
			c.JSON(http.StatusInternalServerError , gin.H{"error":msg})
			return 

		 }
		 token , refreash_token , _ := generate.TokenGenerate(*founduser.Email , *founduser.First_Name , *founduser.Last_Name , *founduser.User_ID) 

		 defer cancel()

		 generate.UpdateAllTokens(token , refreash_token , *founduser.User_ID)

		 c.JSON(http.StatusFound , founduser)
	}
}



func SearchProduct() gin.HandlerFunc{

	return func (c *gin.Context)  {
		var productlist [] model.Product 
		var ctx , cancel = context.WithTimeout(context.Background() , 100*time.Second)

		defer cancel()

		cursor , err := ProductCollection.Find(ctx , bson.D{{}})
		if err!= nil{
			c.IndentedJSON(http.StatusInternalServerError, "Something went wrong")
			return  
		}

		err = cursor.All(ctx, &productlist)

		if err!=nil{
			log.Panicln(err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return 
		}

		defer cursor.Close(ctx)

		if err := cursor.Err(); err!= nil{
			log.Panicln(err)
			c.IndentedJSON(400,"Invalid")
			return  

		}

		defer cancel()

		c.IndentedJSON(200, productlist)	
	}

}

func SearchProductByQuery() gin.HandlerFunc{

	return func(c *gin.Context){
		var SearchProducts [] model.Product 	
		queryParm := c.Query("name")

		if queryParm == "" {
			log.Panicln("Query is empty")
			c.Header("Content-Type","Application/json")
			c.JSON(http.StatusNotFound, gin.H{"error":"Invali"})
			c.Abort()
			return 
		}
		var ctx , cancel = context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel() 

		searchqueryDb , err :=   ProductCollection.Find(ctx , bson.M{"Product_name": bson.M{"$regex":queryParm}})

		if err != nil{
			c.IndentedJSON(404,"Somthing went wrong")

			return 
		}

		err = searchqueryDb.All(ctx , &SearchProducts)

		if err != nil{
			log.Panicln(err)
			c.IndentedJSON(404,"Somthing went wrong")
			return 
		}

		defer searchqueryDb.Close(ctx)

		if err := searchqueryDb.Err(); err!= nil{
			log.Panicln(err)
			c.IndentedJSON(400,"Invalid")
			return  

		}

		defer cancel()

		c.IndentedJSON(200, SearchProducts)
	}
}