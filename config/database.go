package config

import (
	"database/sql"
	"log"

	_ "github.com/denisenkom/go-mssqldb"
)

var DB *sql.DB

func ConnectDB() {

	connString := "sqlserver://sa:BusOn@123@dev.sellerkit.in:3303?database=GoAPI"

	var err error

	DB, err = sql.Open("sqlserver", connString)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to SQL Server")
}
