package rss

import "time"

// Feed 代表一个 RSS 订阅源
type Feed struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Name        string     `gorm:"size:255;not null" json:"name"`
	URL         string     `gorm:"size:1024;uniqueIndex;not null" json:"url"`
	SiteURL     string     `gorm:"size:1024" json:"site_url"`
	Description string     `gorm:"size:1024" json:"description"`
	Enabled     bool       `gorm:"default:true" json:"enabled"`
	LastFetched *time.Time `json:"last_fetched"`
}

// Item 代表 RSS 的一篇文章
type Item struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	FeedID    uint       `gorm:"index;not null" json:"feed_id"`
	Title     string     `gorm:"size:512;not null" json:"title"`
	Link      string     `gorm:"size:1024;uniqueIndex" json:"link"`
	Content   string     `gorm:"type:text" json:"content"`
	Published *time.Time `json:"published"`
}
