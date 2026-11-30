package config

// this is the file where we write the queries realted to the basic config of the DB

import (
	env "AuthinGo/config"
	"database/sql"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

func SetupDB() (*sql.DB, error) {
	cfg := mysql.NewConfig()

	cfg.User = env.GetString("DB_USER", "root")
	cfg.Passwd = env.GetString("DB_PASSWORD", "") // Ensure a fallback string is passed if required by your env helper
	cfg.Net = "tcp"
	cfg.Addr = env.GetString("DB_ADDR", "127.0.0.1:3306")
	cfg.DBName = env.GetString("DBName", "auth_dev")
	fmt.Println("Connecting to the DataBase")

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		fmt.Println("Error Connecting the DataBase")
		return nil, err
	}

	fmt.Println("Trying to Connect to the DataBase")

	pingErr := db.Ping()
	if pingErr != nil {
		fmt.Println("Error Pinging the DataBase")
		return nil, pingErr
	}

	fmt.Println("Connected to the database", cfg.DBName)

	return db, nil
}
