package db

import (
	"fmt"
	"log"

	"fiber-pg/lib"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DB() *gorm.DB {
	dsn := lib.GetEnvDatabaseURL()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("db connected successfully!")
	return db
}
