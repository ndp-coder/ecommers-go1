package tokens 

import (
	"os"
	"time"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo"
	"ecommers-site/database"
	"log" 
	jwt "github.com/dgrijalva/jwt-go"
	 
	
)

type SignedDetails struct {
	Email     string
	First_Name string
	Last_Name  string
	Uid       string
	jwt.StandardClaims
}

var UserData *mongo.Collection = database.UserData(database.Client , "Users")

var SecretKey = os.Getenv("SECRET_KEY")


func TokenGenerate(email string , first_Name string , last_Name string , uid string ) (signedtoken string , signedrefreashtoken string , err error){
	claims := &SignedDetails {
		Email : email ,
		First_Name : first_Name , 
		Last_Name : last_Name ,
		Uid : uid , 
		StandardClaims : jwt.StandardClaims{
				ExpiresAt : time.Now().Local().Add(time.Hour * time.Duration(24)).Unix(),
		},

	}

	refreshClaims := &SignedDetails {
		StandardClaims : jwt.StandardClaims{
				ExpiresAt : time.Now().Local().Add(time.Hour * time.Duration(168)).Unix(),
		},

	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(SecretKey))


	if err != nil{
		return "","",err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(SecretKey))

	if err != nil{
		log.Panic(err)
		return
	}

	return token , refreshToken , err
}

func ValidateToken(signedtoken string) (claims *SignedDetails , msg string){
	token , err  :=jwt.ParseWithClaims(signedtoken , &SignedDetails{} , func(token *jwt.Token) (interface{} , error){
		return []byte(SecretKey) , nil
	})

	if err != nil{
		msg = err.Error()
		return 
	}	

	claims , ok := token.Claims.(*SignedDetails)
	if !ok{
		msg = "the token is invalid"
		msg = err.Error()
		return 
	}

	if claims.ExpiresAt < time.Now().Local().Unix() {
		msg = "token is expired"
		return nil, msg
	}
	return claims, ""
}

func UpdateAllTokens(signedtoken string , signedrefreashtoken string , userId string)(err error){

	var ctx , cancel = context.WithTimeout(context.Background() , 100*time.Second)
	var updateobj primitive.D	

	updateobj = append(updateobj , bson.E{Key : "token" , Value : signedtoken})
	updateobj = append(updateobj , bson.E{Key : "refreash_token" , Value : signedrefreashtoken})	
	Updated_At , _ := time.Parse(time.RFC3339 , time.Now().Format(time.RFC3339))
	updateobj = append(updateobj , bson.E{Key : "updated_at" , Value : Updated_At})	

	upsert := true
	filter := bson.M{"user_id" : userId}
	opt := options.UpdateOptions{
		Upsert : &upsert,
	}	
	UserData.UpdateOne(ctx , filter , bson.D{{Key : "$set" , Value : updateobj}} , &opt)

	defer cancel()

	if err != nil{
		log.Panic(err)
		return
	}

	
return nil
}