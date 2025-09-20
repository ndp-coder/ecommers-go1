main.go : entry point 

controllers/ → Core logic for different features.
                                                                    

 `controllers.go`  General functions for user-related actions like **signup** or **login**.        
 `cart.go`         Logic for **shopping cart**, e.g., add to cart, remove item, checkout.          
 `address.go`      Logic for handling **user addresses** (add, update, delete shipping addresses). 


database/ → Connects to MongoDB.
                                                                        

 `cart.go` *(inside database)*  Might contain helper database functions specifically for the cart.                    
 `databasesetup.go`             Main **MongoDB connection setup** (like configuring Wi-Fi before using the internet). 


middlewares/ → Authentication & security checks.
                                                  

 `middleware.go`  Contains authentication logic like **JWT token verification**. 


model/ → Data structure definitions.
                                                                                   

 `models.go`  Contains **structs** like `User`, `Product`, `Order`, etc. These define how your data looks in Go. 


routs/ → Manages endpoints.
                                           
 `routs.go`  Defines routes like `/signup`, `/addtocart`, `/products`. 


tokens/ → Handles JWT tokens.

 `tokengen.go`  Functions to **create and validate tokens** for login authentication. 


