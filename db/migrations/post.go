package migrations

import (
	"fmt"

	"fiber-pg/db"
	"fiber-pg/db/models"
)

func PostMigration() {
	err := db.DB().AutoMigrate(&models.Post{})
	if err != nil {
		panic(err)
	}
	fmt.Println("Post models migrated successfully!")
}
