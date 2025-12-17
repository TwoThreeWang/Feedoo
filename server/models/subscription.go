package models

import (
	"time"
)

type Subscription struct {
	UserID         uint   `gorm:"primaryKey" json:"UserID"`
	FeedID         uint   `gorm:"primaryKey" json:"FeedID"`
	Title          string `json:"Title"`
	Category       string `json:"Category"`
	LastReadAnchor time.Time

	// Associations
	User User `gorm:"foreignKey:UserID" json:"-"`
	Feed Feed `gorm:"foreignKey:FeedID" json:"Feed"`
}
