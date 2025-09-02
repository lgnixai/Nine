package rss

// CreateFeedRequest 请求体
type CreateFeedRequest struct {
	Name        string `json:"name" binding:"required"`
	URL         string `json:"url" binding:"required,url"`
	SiteURL     string `json:"site_url"`
	Description string `json:"description"`
	Enabled     *bool  `json:"enabled"`
}

// UpdateFeedRequest 请求体
type UpdateFeedRequest struct {
	ID          uint   `json:"id" binding:"required"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	SiteURL     string `json:"site_url"`
	Description string `json:"description"`
	Enabled     *bool  `json:"enabled"`
}

// FeedResponse 响应体
type FeedResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	SiteURL     string `json:"site_url"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// ItemResponse 文章响应体
type ItemResponse struct {
	ID        uint   `json:"id"`
	FeedID    uint   `json:"feed_id"`
	Title     string `json:"title"`
	Link      string `json:"link"`
	Content   string `json:"content"`
	Published string `json:"published,omitempty"`
}

// FeedListResponse 列表响应
type FeedListResponse struct {
	Items []FeedResponse `json:"items"`
}

func toFeedResponse(f *Feed) *FeedResponse {
	if f == nil {
		return nil
	}
	return &FeedResponse{
		ID:          f.ID,
		Name:        f.Name,
		URL:         f.URL,
		SiteURL:     f.SiteURL,
		Description: f.Description,
		Enabled:     f.Enabled,
	}
}

func toFeedListResponse(list []Feed) *FeedListResponse {
	res := &FeedListResponse{Items: make([]FeedResponse, 0, len(list))}
	for _, f := range list {
		res.Items = append(res.Items, *toFeedResponse(&f))
	}
	return res
}
