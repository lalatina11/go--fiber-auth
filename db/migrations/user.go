package migrations

import (
	"fmt"

	"fiber-pg/db"
	"fiber-pg/db/models"
)

func UserMigration() {
	err := db.DB().AutoMigrate(&models.User{})
	if err != nil {
		panic(err)
	}
	fmt.Println("User model migrated successfully!")
}
