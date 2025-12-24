package dtos

import "stocks_api/db"

type FiltersResponse struct {
	Actions []db.ActionType `json:"actions"`
	Ratings []db.RatingType `json:"ratings"`
}
