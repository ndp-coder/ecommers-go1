package controllers

import (
	"context"
	"ecommers-site/model"
	"net/http"
	"time"
	"log"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)


func AddAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		user_id := c.Query("id")

		if user_id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
			return
		}

		addressObjectID, err := primitive.ObjectIDFromHex(user_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user id"})
			return
		}

		var addresses model.Address
		addresses.Address_ID = primitive.NewObjectID()

		if err = c.BindJSON(&addresses); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		filter_match := bson.D{{Key: "$match", Value: bson.D{{Key: "_id", Value: addressObjectID}}}}
		unwind := bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$address"}}}}
		grouping := bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$address_id"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}}

		pointCursor, err := UserCollection.Aggregate(ctx, mongo.Pipeline{filter_match, unwind, grouping})
		if err != nil {
			log.Println("Aggregation error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		var addressinfo []bson.M
		if err = pointCursor.All(ctx, &addressinfo); err != nil {
			log.Println("Cursor error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		var size int32
		for _, address_no := range addressinfo {
			count := address_no["count"]
			size = count.(int32)
		}

		if size < 2 {
			filter := bson.D{{Key: "_id", Value: addressObjectID}}
			update := bson.D{{Key: "$push", Value: bson.D{{Key: "address", Value: addresses}}}}

			_, err := UserCollection.UpdateOne(ctx, filter, update)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add address"})
				return
			}

			c.JSON(http.StatusOK, gin.H{"message": "Address added successfully"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not allowed to add more than 2 addresses"})
		}
	}
}

func EditHomeAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		user_id := c.Query("id")
		if user_id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
			return
		}

		usert_id, err := primitive.ObjectIDFromHex(user_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		var Editaddress model.Address
		if err = c.BindJSON(&Editaddress); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		filter := bson.D{{Key: "_id", Value: usert_id}}
		update := bson.D{{Key: "$set", Value: bson.D{
			{Key: "address.0.house_name", Value: Editaddress.House},
			{Key: "address.0.street_name", Value: Editaddress.Street},
			{Key: "address.0.city_name", Value: Editaddress.City},
			{Key: "address.0.pin_code", Value: Editaddress.Pincode},
		}}}

		_, err = UserCollection.UpdateOne(ctx, filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Home address updated successfully"})
	}
}

func EditWorkAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		user_id := c.Query("id")
		if user_id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
			return
		}

		usert_id, err := primitive.ObjectIDFromHex(user_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		var Editaddress model.Address
		if err = c.BindJSON(&Editaddress); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		filter := bson.D{{Key: "_id", Value: usert_id}}
		update := bson.D{{Key: "$set", Value: bson.D{
			{Key: "address.1.house_name", Value: Editaddress.House},
			{Key: "address.1.street_name", Value: Editaddress.Street},
			{Key: "address.1.city_name", Value: Editaddress.City},
			{Key: "address.1.pin_code", Value: Editaddress.Pincode},
		}}}

		_, err = UserCollection.UpdateOne(ctx, filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Work address updated successfully"})
	}
}

func Delete_Address() gin.HandlerFunc {
	return func(c *gin.Context) {
		user_id := c.Query("id")
		if user_id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"})
			return
		}

		addresses := make([]model.Address, 0)

		usert_id, err := primitive.ObjectIDFromHex(user_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		filter := bson.D{{Key: "_id", Value: usert_id}}
		update := bson.D{{Key: "$set", Value: bson.D{{Key: "address", Value: addresses}}}}

		_, err = UserCollection.UpdateOne(ctx, filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete addresses"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Addresses deleted successfully"})
	}
}
