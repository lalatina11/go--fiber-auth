package models

import "time"

type Post struct {
	// GORM does not have a native cuid type, so we'll use a string for the ID.
	ID          uint   `json:"id" gorm:"primarykey;autoIncrement"`
	Description string `json:"description"`
	Image       string `json:"image"`
	// The `gorm:"column:user_id"` tag explicitly sets the foreign key column name.
	// This matches the `userId` field in the Prisma schema.
	UserID string `json:"user_id" gorm:"not null"`
	// `ForeignKey:UserID` defines the foreign key relationship.
	// `references:ID` points to the primary key of the User model.
	// `OnDelete:CASCADE` handles the cascading delete, matching the Prisma `onDelete: Cascade`.
	User      User `json:"user" gorm:"foreignKey:user_id;references:id;OnDelete:CASCADE"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
