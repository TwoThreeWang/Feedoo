package models

import "gorm.io/gorm"

type Feed struct {
	gorm.Model
	URL     string `gorm:"uniqueIndex;not null"` // RSS URL
	SiteURL string
	Title   string
	IconURL string
}
