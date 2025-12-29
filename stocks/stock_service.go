package stocks

import (
	"context"
	"strings"

	"stocks_api/db"
	"stocks_api/shared"
	"stocks_api/stocks/dtos"
)

type StockService struct {
	queries *db.Queries
}

func NewStockService(queries *db.Queries) *StockService {
	return &StockService{queries: queries}
}

func (s *StockService) GetStocks(ctx context.Context, filters dtos.StockFilters) (*dtos.StockListResponse, *shared.StockError) {
	filters.SetDefaults()

	params := db.GetStocksParams{
		// Add 1 to limit to check if there are more records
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
		return nil, shared.NewNotFoundError("No se encontraron acciones con los filtros proporcionados")
	}

	// are there more records?
	hasMore := len(stocks) > filters.Limit
	if hasMore {
		stocks = stocks[:filters.Limit] // remove the extra record
	}

	response := &dtos.StockListResponse{
		Data:    make([]dtos.StockResponse, len(stocks)),
		Limit:   filters.Limit,
		HasMore: hasMore,
	}
	for i, stock := range stocks {
		response.Data[i] = dtos.StockResponse{
			ID:          int(stock.ID),
			Symbol:      strings.TrimSpace(stock.Ticker),
			CompanyName: stock.Company,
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

	if hasMore && len(response.Data) > 0 {
		lastID := response.Data[len(response.Data)-1].ID
		response.NextPage = &lastID
	}

	return response, nil
}

func (s *StockService) GetFilters(ctx context.Context) (*dtos.StockFiltersResponse, *shared.StockError) {
	response := dtos.NewStockFiltersResponse()
	return response, nil
}

func (s *StockService) GetStockDetail(ctx context.Context, ticker string) (*dtos.StockResponse, *shared.StockError) {
	stock, err := s.queries.GetStockByTicker(ctx, ticker)
	if err != nil {
		return nil, shared.NewNotFoundError("Acción no encontrada")
	}

	var response = &dtos.StockResponse{
		ID:          int(stock.ID),
		Symbol:      stock.Ticker,
		CompanyName: stock.Company,
		Action:      string(stock.Action),
		Time:        stock.Time.Time,
	}

	if stock.TargetFrom.Valid {
		val := float64(stock.TargetFrom.Int.Int64()) / 100
		response.TargetFrom = &val
	}

	if stock.TargetTo.Valid {
		val := float64(stock.TargetTo.Int.Int64()) / 100
		response.TargetTo = &val
	}

	if stock.RatingFrom.Valid {
		rating := string(stock.RatingFrom.RatingType)
		response.RatingFrom = &rating
	}

	if stock.RatingTo.Valid {
		rating := string(stock.RatingTo.RatingType)
		response.RatingTo = &rating
	}

	return response, nil
}

func (s *StockService) GetStockRecommendations(ctx context.Context, limit int) (*[]dtos.StockResponse, *shared.StockError) {
	recommendations, err := s.queries.GetStockRecommendation(ctx, int32(limit))
	if err != nil {
		return nil, shared.NewNotFoundError("No se encontraron recomendaciones de acciones")
	}

	var response []dtos.StockResponse
	for _, stock := range recommendations {
		stockResp := dtos.StockResponse{
			ID:          int(stock.ID),
			Symbol:      strings.TrimSpace(stock.Ticker),
			CompanyName: stock.Company,
			Action:      string(stock.Action),
			Time:        stock.Time.Time,
		}
		if stock.TargetFrom.Valid {
			val := float64(stock.TargetFrom.Int.Int64()) / 100
			stockResp.TargetFrom = &val
		}
		if stock.TargetTo.Valid {
			val := float64(stock.TargetTo.Int.Int64()) / 100
			stockResp.TargetTo = &val
		}
		if stock.RatingFrom.Valid {
			rating := string(stock.RatingFrom.RatingType)
			stockResp.RatingFrom = &rating
		}
		if stock.RatingTo.Valid {
			rating := string(stock.RatingTo.RatingType)
			stockResp.RatingTo = &rating
		}
		response = append(response, stockResp)
	}
	return &response, nil
}
