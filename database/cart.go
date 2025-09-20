package database

import (
	"context"
	"ecommers-site/model"
	"errors"
	"log"
	"time"
	
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	
)

var (
	errCantFindProduct = errors.New("error cant find product")
	errCantDecodeProduct = errors.New("error cant decode product ")
	erruserNotValid = errors.New("this user is not valid")
	errCantUpdateUser = errors.New("error cant update item")
	errCantRemoveItem = errors.New("error cant remove item")
	errCantGetItme = errors.New("error cant get item")
	errCantBuyCartItem = errors.New("error cant buy item from cart")
)

func AddProductToCart(ctx context.Context , productCollection *mongo.Collection , userCollection *mongo.Collection , productID primitive.ObjectID , userID string) error {

	seachfromdb , err := productCollection.Find(ctx , bson.M{"_id": productID})

	if err != nil{
		log.Panicln(err)
		return errCantFindProduct
	}

		var productcart []model.ProductUser  
		err = seachfromdb.All(ctx , &productcart)
		if err != nil{
			log.Panicln(err)
			return errCantDecodeProduct
		}
		
		id , err := primitive.ObjectIDFromHex(userID) 
		if err != nil{
			log.Panicln(err)
			return erruserNotValid
		}	


		filter := bson.D{{Key: "_id", Value: id}}
		update := bson.D{{Key: "$push" , Value: bson.D{{Key: "usercart" , Value: bson.D{{Key: "$each" , Value: productcart}}}}}}
		_, err = userCollection.UpdateOne(ctx , filter , update)
		if err != nil{
			log.Panicln(err)
			return errCantUpdateUser
		}
		return nil

}

func RemoveCartItem(ctx context.Context ,productCollection , userCollection *mongo.Collection , productId primitive.ObjectID , userId string) error {
	id , err := primitive.ObjectIDFromHex(userId)
	if err != nil{
		log.Panicln(err)
		return erruserNotValid
	}	

	filter := bson.D{primitive.E{Key: "_id", Value: id}} 
	update := bson.M{"$pull": bson.M{"usercart": bson.M{"_id": productId}}}
	_ , err = userCollection.UpdateMany(ctx , filter , update)
	if err != nil{
		log.Panicln(err)
		return errCantRemoveItem
	}
	return nil 
}

func BuyItemFromCart(ctx context.Context  , userCollection *mongo.Collection , userId string) error {
	id , err := primitive.ObjectIDFromHex(userId)
	if err != nil{
		log.Panicln(err)
		return erruserNotValid
	}
	var getcartitems model.User

	var ordercart model.Order 

	ordercart.Order_ID = primitive.NewObjectID() 
	ordercart.Ordered_At = time.Now() 
	ordercart.Order_Cart = make([]model.ProductUser , 0)
	ordercart.Payment_Method.COD = true  

	unwind := bson.D{{Key:"$unwind", Value : bson.D{primitive.E{Key:"path",Value:"$usercart"}}}}
	grouping := bson.D{{Key:"$group", Value : bson.D{primitive.E{Key:"_id",Value :"$_id"} , {Key : "total" , Value : bson.D{primitive.E{Key:"$sum",Value:"$usercart.price"}}}}}}	

	currentresults , err :=  userCollection.Aggregate(ctx , mongo.Pipeline{ unwind , grouping})
	ctx.Done()  

	if err != nil{
		log.Panicln(err)
		return errCantGetItme
	}

	var getusercart []bson.M 
	if err = currentresults.All(ctx , &getusercart) ; err != nil {
		log.Panicln(err)
		return errCantGetItme
	}	
	 var total uint32 
	 for _ , json := range getusercart {
		 sum := json["total"]
		 total = sum.(uint32)
	 }	
	 price := uint16(total)
	ordercart.Price = &price
 

	 filter := bson.D{primitive.E{Key: "_id", Value: id}}
	 update := bson.D{{Key: "$push" , Value:  bson.D{{Key: "orders" , Value: ordercart}}}}

	 _, err = userCollection.UpdateOne(ctx , filter , update)
	if err != nil{
		log.Panicln(err)
		return errCantUpdateUser
	}
	err = userCollection.FindOne(ctx , bson.D{primitive.E{Key:"_id",Value :id}}).Decode(&getcartitems)
	if err != nil{
		log.Panicln(err)
		return errCantGetItme
	}	
	filter1 := bson.D{primitive.E{Key: "_id", Value: id}} 
	update1 := bson.M{"$set": bson.M{"orders.$.order_list": bson.M{"$each": getcartitems.UserCart}}}
	_, err = userCollection.UpdateOne(ctx , filter1 , update1)
	if err != nil{
		log.Panicln(err)
		return errCantUpdateUser
	}
	usercart_empty := make([]model.ProductUser , 0)	

	filter3 := bson.D{primitive.E{Key: "_id", Value: id}} 
	update3 := bson.D{{Key : "$set", Value : bson.M{"usercart": usercart_empty}}} 

	_, err = userCollection.UpdateOne(ctx , filter3 , update3)
	if err != nil{
		log.Panicln(err)
		return errCantUpdateUser
	}
	return nil

}

// func InstantBuy(ctx context.Context , productCollection , userCollection *mongo.Collection , productId primitive.ObjectID , userId string) error {
// 	id , err := primitive.ObjectIDFromHex(userId)
// 	if err != nil{
// 		log.Panicln(err)
// 		return erruserNotValid
// 	}	
// 	var product_details []model.ProductUser 

// 	var order_details model.Order 

// 	order_details.Order_ID = primitive.NewObjectID() 
// 	order_details.Ordered_At = time.Now() 
// 	order_details.Order_Cart = make([]model.ProductUser , 0)
// 	order_details.Payment_Method.COD = true

// 	err = productCollection.FindOne(ctx , bson.D{primitive.E{Key:"_id",Value :productId}}).Decode(&product_details)  
// 	if err != nil{	
// 		log.Panicln(err)
// 	}
// 	order_details.Price = product_details.Price 

// 	fiter := bson.D{primitive.E{Key: "_id", Value: id}} 
// 	update := bson.D{{Key: "$push" , Value:  bson.D{{Key: "orders" , Value: order_details}}}}	
//      _ , err = userCollection.UpdateOne(ctx , fiter , update)
// 	if err != nil{
// 		log.Panicln(err)
// 		return errCantBuyCartItem
// 	}

// 	filter2 := bson.D{primitive.E{Key: "_id", Value: id}}
// 	update2 := bson.M{"$push": bson.M{"orders.$.order_list": product_details}}
// 	_ , err = userCollection.UpdateOne(ctx , filter2 , update2)	
// 	if err != nil{
// 		log.Panicln(err)
// 		return errCantUpdateUser
// 	}	 
// 	return nil

// }

func InstantBuy(ctx context.Context, productCollection, userCollection *mongo.Collection, productId primitive.ObjectID, userId string) error {
    id, err := primitive.ObjectIDFromHex(userId)
    if err != nil {
        log.Panicln(err)
        return erruserNotValid
    }

    var product_details model.ProductUser
    var order_details model.Order

   
    order_details.Order_ID = primitive.NewObjectID()
    order_details.Ordered_At = time.Now()
    order_details.Order_Cart = []model.ProductUser{} 
    order_details.Payment_Method.COD = true

   
    err = productCollection.FindOne(ctx, bson.D{{Key: "_id", Value: productId}}).Decode(&product_details)
    if err != nil {
        log.Panicln(err)
        return errCantFindProduct
    }

    order_details.Price = product_details.Price
    order_details.Order_Cart = append(order_details.Order_Cart, product_details)

   
    filter := bson.D{{Key: "_id", Value: id}}
    update := bson.D{{Key: "$push", Value: bson.D{{Key: "orders", Value: order_details}}}}
    _, err = userCollection.UpdateOne(ctx, filter, update)
    if err != nil {
        log.Panicln(err)
        return errCantBuyCartItem
    }


    update2 := bson.M{"$push": bson.M{"orders.$.order_list": product_details}}
    _, err = userCollection.UpdateOne(ctx, filter, update2)
    if err != nil {
        log.Panicln(err)
        return errCantUpdateUser
    }

    return nil
}
