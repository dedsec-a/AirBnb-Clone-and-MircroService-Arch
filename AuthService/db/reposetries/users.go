package db

import (
	"AuthinGo/models"
	"database/sql"
	"fmt"

	"github.com/ydb-platform/ydb-go-sdk/v3/table/result"
)

type UserRepository interface { // this decouples the whole arch
	GetUserByID() error
	Create(username string , email string , hassedPassword string) (*models.User, error)
	GetAll() ([] *models.User , error)
	DeleteById(id int64) error


}

type UserRepositoryImp struct {
	db *sql.DB // used to make Db Queries

}

func NewUserRepository(db *sql.DB) UserRepository{
	return &UserRepositoryImp{
		db: db,
	}
}

func (u *UserRepositoryImp) Create(username string , email string , hassedPassword string) (*models.User , error){
	query:= "INSERT INTO Users(id, username , email , password) VALUES (? ? ?)"
	res , err := u.db.Exec(query , username , email , hassedPassword)

	if err != nil{
		fmt.Println("Error Inserting the User" , err)
		return nil , err
	}
	//  else the value is instered
	rowsAffected , rowErr := res.RowsAffected()

	if rowErr != nil{
		fmt.Println("Error Getting rows affected")
		return nil , rowErr
	}
	if rowsAffected == 0 {
		fmt.Println("No Rows were Affected")
		return nil , nil
	}

		fmt.Println("User created Successfully , rows Affected", rowsAffected)

		//  to return a user we will have to fetch the user
	 

	return  nil , nil
}

func (u *UserRepositoryImp) GetUserByID() error {
	fmt.Println("The User is being created in the DB ")
	//  Step 1 --> Prepare the Raw Query
	query :=  "SELECT * from users where id = ?"
	//  Step 2 Execute the query
	row := u.db.QueryRow(query , 1) // to read the data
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

func (u *UserRepositoryImp) GetAll() ([] *models.User , error){
	// This function Fetches all the users from the DB
	query := "Select id  , username from users"

	rows , err := u.db.Query(query)

	if err!= nil { // some error happend
		fmt.Println("Error Fetching the User Details")
		return nil , err

	}
	//  we got some resonse in the rows col
	var users []* models.User

	for rows.Next(){
		user := &models.User{}

		if err := row.Scan()
	}

	return nil , nil

	


}

func (u *UserRepositoryImp) DeleteById(id int64) error{
	// This function deletes a User by the given User Id
	query := "Delete from users where id = ?"
	results , err := u.db.query(query ,1 ) // the sql syntax and the no of args that it can take
	if err != nil{
		fmt.Println("Error deleting the Data" , err)
		return err
	}

	// we need to verfiry the rows affected
	rowsAffected  , err := results.RowsAffected()
	if err != nil {
		return err
	} 

	if rowsAffected == 0{
		return fmt.Errorf("No user Found with the given Id")
	}	

	//  if not means that the user was found and was deleted succesfully
	fmt.Println("The user is Deleted Successfully" , row)
	return nil  
}