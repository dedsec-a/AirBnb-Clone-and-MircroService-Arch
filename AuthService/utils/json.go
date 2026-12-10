package utils

import "net/http"

//  here i need to write a function to read and validate a json body

func ReadJsonBody() error{
	return nil
}

func WriteJsonErrorResponse(w http.ResponseWriter ,  status int  , message string , err error) error {
	return nil
}