package services

import (
	"context"
	"strings"

	"stocks_api/db"
	"stocks_api/dtos"
	"stocks_api/shared"
)

type StockService struct {
	queries *db.Queries
}

func NewStockService(queries *db.Queries) *StockService {
	return &StockService{queries: queries}
}

func (s *StockService) GetStocks(ctx context.Context, filters dtos.StockFilters) (*dtos.StockListResponse, error) {
	filters.SetDefaults()

	// Pedimos un registro extra para saber si hay más páginas
	params := db.GetStocksParams{
		Limit: int32(filters.Limit + 1),
	}

	if filters.Cursor != nil {
		cursor := int32(*filters.Cursor)
		params.Cursor = &cursor
	}
	if filters.SearchText != nil {
		params.SearchText = filters.SearchText
	}
	if filters.CompanyName != nil {
		params.CompanyName = filters.CompanyName
	}
	if filters.Symbol != nil {
		params.Symbol = filters.Symbol
	}
	if filters.Action != nil {
		params.Action = db.NullActionType{ActionType: db.ActionType(*filters.Action), Valid: true}
	}
	if filters.RatingFrom != nil {
		params.RatingFrom = db.NullRatingType{RatingType: db.RatingType(*filters.RatingFrom), Valid: true}
	}
	if filters.RatingTo != nil {
		params.RatingTo = db.NullRatingType{RatingType: db.RatingType(*filters.RatingTo), Valid: true}
	}

	stocks, err := s.queries.GetStocks(ctx, params)
	if err != nil {
		return nil, err
	}

	// Determinar si hay más páginas
	hasMore := len(stocks) > filters.Limit
	if hasMore {
		stocks = stocks[:filters.Limit] // Quitar el registro extra
	}

	response := &dtos.StockListResponse{
		Data:    make([]dtos.StockResponse, len(stocks)),
		Limit:   filters.Limit,
		HasMore: hasMore,
	}
	for i, stock := range stocks {
		response.Data[i] = dtos.StockResponse{
			ID:          int(stock.ID),
			TickerID:    int(stock.TickerID),
			Symbol:      strings.TrimSpace(*stock.Symbol),
			CompanyName: *stock.CompanyName,
			Action:      string(stock.Action),
			Time:        stock.Time.Time,
		}

		if stock.TargetFrom.Valid {
			val := float64(stock.TargetFrom.Int.Int64()) / 100
			response.Data[i].TargetFrom = &val
		}
		if stock.TargetTo.Valid {
			val := float64(stock.TargetTo.Int.Int64()) / 100
			response.Data[i].TargetTo = &val
		}
		if stock.RatingFrom.Valid {
			rating := string(stock.RatingFrom.RatingType)
			response.Data[i].RatingFrom = &rating
		}
		if stock.RatingTo.Valid {
			rating := string(stock.RatingTo.RatingType)
			response.Data[i].RatingTo = &rating
		}
	}

	// Si hay más páginas, establecer el cursor del último registro
	if hasMore && len(response.Data) > 0 {
		lastID := response.Data[len(response.Data)-1].ID
		response.NextPage = &lastID
	}

	return response, nil
}

func (s *StockService) GetFilters(ctx context.Context) (*dtos.FiltersResponse, error) {

	response := &dtos.FiltersResponse{
		Actions: shared.AllActions[:],
		Ratings: shared.AllRatings[:],
	}

	return response, nil
}
