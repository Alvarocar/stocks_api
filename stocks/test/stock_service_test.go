package services

import (
	"testing"

	"stocks_api/stocks/dtos"

	"github.com/stretchr/testify/assert"
)

func TestStockFilters_SetDefaults(t *testing.T) {
	tests := []struct {
		name          string
		filters       dtos.StockFilters
		expectedLimit int
	}{
		{
			name:          "Default limit when zero",
			filters:       dtos.StockFilters{Limit: 0},
			expectedLimit: 20,
		},
		{
			name:          "Limit capped at 100",
			filters:       dtos.StockFilters{Limit: 150},
			expectedLimit: 100,
		},
		{
			name:          "Custom valid limit",
			filters:       dtos.StockFilters{Limit: 50},
			expectedLimit: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.SetDefaults()
			assert.Equal(t, tt.expectedLimit, tt.filters.Limit)
		})
	}
}

func TestStockFilters_CursorPagination(t *testing.T) {
	cursor := 100
	filters := dtos.StockFilters{
		Cursor: &cursor,
		Limit:  20,
	}

	assert.NotNil(t, filters.Cursor)
	assert.Equal(t, 100, *filters.Cursor)
}

func TestStockFilters_OptionalFilters(t *testing.T) {
	search := "Apple"
	action := "upgraded by"

	filters := dtos.StockFilters{
		SearchText: &search,
		Action:     &action,
		Limit:      10,
	}

	assert.NotNil(t, filters.SearchText)
	assert.Equal(t, "Apple", *filters.SearchText)
	assert.NotNil(t, filters.Action)
	assert.Equal(t, "upgraded by", *filters.Action)
}
