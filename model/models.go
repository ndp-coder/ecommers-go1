package model 

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID 				primitive.ObjectID		`json:"_id" dson : "_id"`
	First_Name		*string					`json:"first_name" validate: "required, min = 2 , max = 30"`
	Last_Name 	    *string					`json:"last_name" validate: "required, min = 2 , max = 30`
	Password 		*string					`json:"password" validate: "required, min = 2 , max = 30`
	Email 			*string					`json:"email" validate: "email , required, min = 2 , max = 30`
	Phone 			*string					`json:"phone" validate: "required, min = 2 , max = 30`
	Token			*string					`json:"token"`
	Referesh_Token  *string					`json:"refresh_token"`
	Created_At 		time.Time				`json:"created_at"`
	Updated_At 		time.Time				`json:"updated_at"`
	User_ID			*string					`json:"user_id"`
	UserCart		[]ProductUser			`json:"usercart" dson : "usercart"`
	Address_Details []Address				`json:"address" dson : "address"` 
	Order_Status	[]Order					`json:"orderstatus" dson : "orderstatus"`

}

type Product struct {
	Product_ID		primitive.ObjectID	`dson : "_id"`
	Product_Name 	*string				`json:"productname"`
	Price 			*uint64				`json:"price"`
	Rating 			*uint64				`json:"rating"`
	Image 			*string				`json:"image"`


}


type ProductUser struct{
	Product_ID		primitive.ObjectID	`dson : "_id"`
	Product_Name 	*string				`json:"productname" bson:"productname"`
	Price 			*uint16				`json:"price" bson:"price"`
	Rating 			*uint16				`json:"rating" bson:"rating"`
	Image			*string				`json:"image" bson:"image"`


}

type Address struct {

	Address_ID 		primitive.ObjectID	`dson : "_id"`
	House 			*string				`json:"house" bson:"house"`
	Street 			*string				`json:"street" bson:"street"`
	City 			*string				`json:"city" bson:"city"`
	Pincode			*string				`json:"pincode" bson:"pincode"	`


}

type Order struct{

	Order_ID		primitive.ObjectID 			`dson : "_id"`
	Order_Cart 		[]ProductUser 				`json:"ordercard" bson:"order_cart"`
	Ordered_At 		time.Time					`json:"orderat" bson:"ordered_at"`
	Price 			*uint16						`json:"price" bson:"price"`
	Discount 		*float64					`json:"dicount" bson:"discount"`
	Payment_Method 	Payment						`json:"paymentmethod" bson:"payment_method"`

}


type Payment struct{

	Digital bool			
	COD		bool


}