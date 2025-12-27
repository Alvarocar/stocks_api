package dtos

import "time"

type StockResponse struct {
	ID          int       `json:"id"`
	Symbol      string    `json:"symbol"`
	CompanyName string    `json:"companyName"`
	Action      string    `json:"action"`
	TargetFrom  *float64  `json:"targetFrom"`
	TargetTo    *float64  `json:"targetTo"`
	RatingFrom  *string   `json:"ratingFrom"`
	RatingTo    *string   `json:"ratingTo"`
	Time        time.Time `json:"time"`
}

type StockListResponse struct {
	Data     []StockResponse `json:"data"`
	NextPage *int            `json:"next_page"`
	Limit    int             `json:"limit"`
	HasMore  bool            `json:"has_more"`
}
