package db

import (
	"AuthinGo/models"
	"database/sql"
	"errors"
	"fmt"
)

type UserRepository interface { // this decouples the whole arch
	GetUserByID() error
	Create(username string , email string , hassedPassword string) (*models.User, error)
	GetAll() (  error)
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
	query := "INSERT INTO users (username, email, password) VALUES (?, ?, ?)"
	res , err := u.db.Exec(query , username , email , hassedPassword)

	if err != nil{
		return nil, fmt.Errorf("insert user: %w", err)
	}
	//  else the value is instered
	rowsAffected , rowErr := res.RowsAffected()

	if rowErr != nil{
		return nil, fmt.Errorf("check inserted rows: %w", rowErr)
	}
	if rowsAffected == 0 {
		return nil, fmt.Errorf("insert user affected no rows")
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get inserted user ID: %w", err)
	}

	fmt.Println("User created Successfully, rows Affected", rowsAffected)
	return &models.User{Id: id, Username: username, Email: email}, nil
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
	query := "SELCET id , username , email , created_at , updated_at from users"
	rows , err := u.db.Query(query)
	if err != nil {
		fmt.Println("Error Retreving the Data"  , err)
		return  nil , err
	}

	defer rows.Close()

	var users []*models.User
	for rows.Next(){
		user := &models.User{}
		if err := rows.Scan(&user.Id  , &user.Username  , &user.Email , &user.CreatedAt , &user.UpdatedAt){
				fmt.Println("Error Scanning the Rows" , err)
		    return nil , err

		}


		users = append(users, user)
	
	}

	if err:= rows.Err(); err != nil {
		fmt.Println("Error With Rows " , err)
	}

	return users , nil

	//  conclusion of the fucntion for getting all the user data

}

func (u *UserRepositoryImp) DeleteById(id int64) error {
	query := "DELETE FROM users WHERE id = ?"

	// 1. Use Exec() for DELETE statements and pass `id` instead of `1`
	result, err := u.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error deleting user: %w", err)
	}

	// 2. Use RowsAffected() on sql.Result to get an int64 count
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}

	// 3. Complete the comparison with 0
	if rowsAffected == 0 {
		return fmt.Errorf("no user found with id %d", id)
	}

	fmt.Println("User deleted successfully:", rowsAffected)
	return nil
}
