package rss

import "gorm.io/gorm"

type Repository interface {
	CreateFeed(feed *Feed) error
	UpdateFeed(feed *Feed) error
	DeleteFeed(id uint) error
	GetFeed(id uint) (*Feed, error)
	ListFeeds() ([]Feed, error)

	CreateItem(item *Item) error
	ListItemsByFeed(feedID uint, limit int) ([]Item, error)
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) CreateFeed(feed *Feed) error { return r.db.Create(feed).Error }
func (r *repository) UpdateFeed(feed *Feed) error { return r.db.Save(feed).Error }
func (r *repository) DeleteFeed(id uint) error    { return r.db.Delete(&Feed{}, id).Error }
func (r *repository) GetFeed(id uint) (*Feed, error) {
	var f Feed
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}
func (r *repository) ListFeeds() ([]Feed, error) {
	var list []Feed
	return list, r.db.Order("id desc").Find(&list).Error
}
func (r *repository) CreateItem(item *Item) error { return r.db.Create(item).Error }
func (r *repository) ListItemsByFeed(feedID uint, limit int) ([]Item, error) {
	var list []Item
	q := r.db.Where("feed_id = ?", feedID).Order("id desc")
	if limit > 0 {
		q = q.Limit(limit)
	}
	return list, q.Find(&list).Error
}
