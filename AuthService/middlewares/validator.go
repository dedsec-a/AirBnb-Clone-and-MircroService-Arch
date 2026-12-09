package middlewares

import (
	"AuthinGo/utils"
	"net/http"
)

func RequestValidator(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload any // we ae expecting some kind of payload to be validated
		// we need to read the body and validae it
		 if err := utils.ReadJsonBody(r  , &payload); err != nil{
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest , "Invalid Request Body" , err)
			return 
		 }

		 if err:= utils.Validator.Struct(payload); err != nil{
			utils.WriteJsonErrorResponse(w , http.StatusBadRequest  , "Validation Failed" , err)
			return
		 }

		 next.ServeHTTP(w ,r)  // we need to call the next fucntion in the chain
	})
}