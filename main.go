package main

import (
	"database/sql"
	"fmt"
	"gin-framework/database"
	"gin-framework/routers"
	"os"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "085262"
	dbname   = "GinFramework"
)

var (
	db  *sql.DB
	err error
)

func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		os.Getenv("PGHOST"),
		os.Getenv("PGPORT"),
		os.Getenv("PGUSER"),
		os.Getenv("PGPASSWORD"),
		os.Getenv("PGDATABASE"))

	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		panic(err)
	}

	database.DBMigrate(db)
	fmt.Println("Connected to database")
	defer db.Close()

	router := routers.StartServer(db)
	router.Run(":" + os.Getenv("PORT"))
}
