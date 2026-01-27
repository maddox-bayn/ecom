package main

import (
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
	"github.com/maddox-bayn/ecom/cmd/api"
	Config "github.com/maddox-bayn/ecom/config"
	"github.com/maddox-bayn/ecom/db"
)

func main() {
	db, err := db.NewMySqlStorage(mysql.Config{
		User:                 Config.Envs.DBUser,
		Passwd:               Config.Envs.DBPassword,
		Addr:                 Config.Envs.DBAddress,
		DBName:               Config.Envs.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	intStorage(db)

	server := api.NewApiServer(":"+Config.Envs.Port, db)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

func intStorage(db *sql.DB) {
	err := db.Ping()
	if err != nil {
		log.Fatal("failed to ping database:", err)
	}
	log.Println("connected to database successfully")
}
