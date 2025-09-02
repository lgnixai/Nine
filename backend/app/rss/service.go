package rss

import (
	"context"
	"errors"
	"time"

	"github.com/mmcdole/gofeed"
)

type Service interface {
	CreateFeed(ctx context.Context, feed *Feed) error
	UpdateFeed(ctx context.Context, feed *Feed) error
	DeleteFeed(ctx context.Context, id uint) error
	GetFeed(ctx context.Context, id uint) (*Feed, error)
	ListFeeds(ctx context.Context) ([]Feed, error)
	ListItems(ctx context.Context, feedID uint, limit int) ([]Item, error)
	FetchOnce(ctx context.Context, feedID uint) (int, error)
	FetchAll(ctx context.Context) (map[uint]int, error)
}

type service struct{ repo Repository }

func NewService(r Repository) Service { return &service{repo: r} }

func (s *service) CreateFeed(ctx context.Context, feed *Feed) error {
	if feed == nil || feed.URL == "" || feed.Name == "" {
		return errors.New("invalid feed")
	}
	return s.repo.CreateFeed(feed)
}

func (s *service) UpdateFeed(ctx context.Context, feed *Feed) error    { return s.repo.UpdateFeed(feed) }
func (s *service) DeleteFeed(ctx context.Context, id uint) error       { return s.repo.DeleteFeed(id) }
func (s *service) GetFeed(ctx context.Context, id uint) (*Feed, error) { return s.repo.GetFeed(id) }
func (s *service) ListFeeds(ctx context.Context) ([]Feed, error)       { return s.repo.ListFeeds() }
func (s *service) ListItems(ctx context.Context, feedID uint, limit int) ([]Item, error) {
	return s.repo.ListItemsByFeed(feedID, limit)
}

// 辅助：抓取记录时间
func (s *service) markFetched(id uint) {
	if f, err := s.repo.GetFeed(id); err == nil {
		now := time.Now()
		f.LastFetched = &now
		_ = s.repo.UpdateFeed(f)
	}
}

// FetchOnce 抓取单个订阅源，返回新增条数
func (s *service) FetchOnce(ctx context.Context, feedID uint) (int, error) {
	f, err := s.repo.GetFeed(feedID)
	if err != nil {
		return 0, err
	}
	if !f.Enabled {
		return 0, nil
	}

	parser := gofeed.NewParser()
	feed, err := parser.ParseURL(f.URL)
	if err != nil {
		return 0, err
	}

	inserted := 0
	for _, it := range feed.Items {
		link := it.Link
		if link == "" && it.GUID != "" {
			link = it.GUID
		}
		if link == "" {
			continue
		}
		item := &Item{FeedID: f.ID, Title: it.Title, Link: link}
		if it.PublishedParsed != nil {
			item.Published = it.PublishedParsed
		}
		if it.Content != "" {
			item.Content = it.Content
		} else {
			item.Content = it.Description
		}
		if err := s.repo.CreateItem(item); err != nil {
			continue
		}
		inserted++
	}
	s.markFetched(f.ID)
	return inserted, nil
}

// FetchAll 抓取所有启用的订阅源
func (s *service) FetchAll(ctx context.Context) (map[uint]int, error) {
	feeds, err := s.repo.ListFeeds()
	if err != nil {
		return nil, err
	}
	res := make(map[uint]int)
	for _, f := range feeds {
		n, _ := s.FetchOnce(ctx, f.ID)
		res[f.ID] = n
	}
	return res, nil
}
