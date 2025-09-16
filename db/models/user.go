package models

import "time"

type User struct {
	// GORM automatically adds a primary key 'ID' by default, but we can customize it.
	// We'll use a string UUID to match the Prisma schema.
	ID        string `json:"id" gorm:"primarykey;type:uuid;default:gen_random_uuid()"`
	Username  string `json:"username" gorm:"unique;not null"`
	Email     string `json:"email" gorm:"unique;not null"`
	Password  string `json:"password"`
	Avatar    string `json:"avatar"`
	Bio       string `json:"bio"`
	Cover     string `json:"cover"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Posts     []Post `json:"posts"` // A user has many posts
}
