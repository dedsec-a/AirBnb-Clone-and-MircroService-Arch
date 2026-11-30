package db

import (
	"AuthinGo/models"
	"database/sql"
	"fmt"
)

type UserRepository interface { // this decouples the whole arch
	GetUserByID() error
}

type UserRepositoryImp struct {
	db *sql.DB // used to make Db Queries

}

func NewUserRepository(db *sql.DB) UserRepository{
	return &UserRepositoryImp{
		db: db,
	}
}

func (u *UserRepositoryImp) GetUserByID() error {
	fmt.Println("The User is being created in the DB ")
	//  Step 1 --> Prepare the Raw Query
	query :=  "SELECT * from users where id = ?"
	//  Step 2 Execute the query
	row := u.db.QueryRow(query , 1) 
	//  Process the Result
	user := &models.User{}
	err := row.Scan(&user.Id ,&user.Username ,  &user.Email , &user.Passowrd , &user.CreatedAt , &user.UpdatedAt)
	if err != nil{
		if err == sql.ErrNoRows{
			fmt.Println("No User found with the Given User Id")
			 
		}else{
			fmt.Println("Error Scanning user:" , err)
			return err 
		}
	}

	fmt.Println("User Fetched Successfully" , user)
	return nil

}