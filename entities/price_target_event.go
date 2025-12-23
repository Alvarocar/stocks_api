package entities

type PriceTargetEvent struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	TickerID    int       `json:"ticker_id"`
	Action      string    `json:"action"`
	TargetFrom  float64   `json:"target_from"`
	TargetTo    float64   `json:"target_to"`
	RatingFrom  string    `json:"rating_from"`
	RatingTo    string    `json:"rating_to"`
	Time        string    `json:"time"`
}