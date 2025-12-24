package dtos

import "time"

type StockResponse struct {
	ID          int       `json:"id"`
	TickerID    int       `json:"ticker_id"`
	Symbol      string    `json:"symbol"`
	CompanyName string    `json:"company_name"`
	Action      string    `json:"action"`
	TargetFrom  *float64  `json:"target_from"`
	TargetTo    *float64  `json:"target_to"`
	RatingFrom  *string   `json:"rating_from"`
	RatingTo    *string   `json:"rating_to"`
	Time        time.Time `json:"time"`
}

type StockListResponse struct {
	Data     []StockResponse `json:"data"`
	NextPage *int            `json:"next_page"`
	Limit    int             `json:"limit"`
	HasMore  bool            `json:"has_more"`
}
