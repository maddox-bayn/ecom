package main

import (
	"log"

	"github.com/go-sql-driver/mysql"
	"github.com/maddox-bayn/ecom/cmd/api"
	"github.com/maddox-bayn/ecom/db"
	"honnef.co/go/tools/config"
)

func main() {
	db, err := db.NewMySqlStorage(mysql.Config{
		User:                 config.Envss.DBUser,
		Passwd:               config.Envss.DBPassword,
		Addr:                 config.Envss.DBAddress,
		DBName:               config.Envss.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})
	server := api.NewApiServer(":8080", nil)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
