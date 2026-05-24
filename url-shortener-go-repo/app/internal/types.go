package shortener

import "time"

type LinkItem struct {
	Code       string    `dynamodbav:"code" json:"code"`
	TargetURL  string    `dynamodbav:"target_url" json:"target_url"`
	OwnerSub   string    `dynamodbav:"owner_sub" json:"owner_sub"`
	CreatedAt  time.Time `dynamodbav:"created_at" json:"created_at"`
	ExpiresAt  int64     `dynamodbav:"expires_at" json:"expires_at"`
	Status     string    `dynamodbav:"status" json:"status"`
	ClickCount int64     `dynamodbav:"click_count" json:"click_count"`
}

type CreateLinkRequest struct {
	URL         string `json:"url"`
	ExpiresDays int    `json:"expires_days,omitempty"`
}

type CreateLinkResponse struct {
	Code      string `json:"code"`
	ShortURL  string `json:"short_url"`
	TargetURL string `json:"target_url"`
}

type ListLinkResponse struct {
	Items []LinkItem `json:"items"`
}
