package extension

import (
	"time"
)

// Extension represents a pluggable module installation record
type Extension struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Unique key for the extension, e.g., "rss"
	Key string `gorm:"uniqueIndex;size:64;not null" json:"key"`
	// Human readable name
	Name string `gorm:"size:128;not null" json:"name"`
	// Current installed version (semantic version if available)
	Version string `gorm:"size:32" json:"version"`
	// Source of the extension (registry URL, git URL, local path, etc.)
	Source string `gorm:"size:512" json:"source"`
	// Type indicates format, e.g., "esm", "wasm", etc.
	Type string `gorm:"size:32;not null" json:"type"`
	// Whether the extension is enabled
	Enabled bool `gorm:"default:false" json:"enabled"`
}
