package utils

import ("golang.org/x/crypto/bycrypt"
"fmt" )

func HashPassoword(password string) (string , error){
	hash , err  := bycrypt.GenerateFromPassword([]byte(password), bycrypt.DefaultCost)
	 
	if err != nil {
		fmt.Println("Error Hashing the password" , err)
	}
	return string(hash) , nil // initally this thing is going to be a byte stream we need to convert it into string
}