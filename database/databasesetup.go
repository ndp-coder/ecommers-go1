package database

import (
	"context"
	"fmt"
	"log"
	"time"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"


)

func DbSet() *mongo.Client { 
	fmt.Println("DBSET is running")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()


	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal("MongoDB connection error:", err)
	}

	
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("MongoDB ping error:", err)
	}

	fmt.Println("Connected to MongoDB successfully!")
	return client
}




var Client *mongo.Client = DbSet()

func UserData (client *mongo.Client , collectionName string) *mongo.Collection {

	var UserCollection  *mongo.Collection = client.Database("Ecommers").Collection(collectionName)
	return  UserCollection

}

func ProductData (client *mongo.Client , collectionName string) *mongo.Collection {

	var ProductCollection  *mongo.Collection = client.Database("Ecommers").Collection(collectionName)
	return  ProductCollection

}