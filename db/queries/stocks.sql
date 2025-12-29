-- name: GetStocks :many
SELECT 
    s.id,
    s.ticker,
    s.action,
    s.target_from,
    s.target_to,
    s.rating_from,
    s.rating_to,
    s.time,
    s.company
FROM stock s
WHERE 
    (sqlc.narg('cursor')::int IS NULL OR s.id > sqlc.narg('cursor')::int)
    AND (sqlc.narg('search_text')::text IS NULL OR 
         s.company ILIKE '%' || sqlc.narg('search_text')::text || '%' OR 
         s.ticker ILIKE '%' || sqlc.narg('search_text')::text || '%')
    AND (sqlc.narg('company_name')::text IS NULL OR s.company ILIKE '%' || sqlc.narg('company_name')::text || '%')
    AND (sqlc.narg('symbol')::text IS NULL OR s.ticker ILIKE '%' || sqlc.narg('symbol')::text || '%')
    AND (sqlc.narg('action')::action_type IS NULL OR s.action = sqlc.narg('action')::action_type)
    AND (sqlc.narg('rating_from')::rating_type IS NULL OR s.rating_from = sqlc.narg('rating_from')::rating_type)
    AND (sqlc.narg('rating_to')::rating_type IS NULL OR s.rating_to = sqlc.narg('rating_to')::rating_type)
ORDER BY s.id ASC
LIMIT sqlc.arg('limit');

-- name: GetStockByTicker :one
SELECT 
    s.id,
    s.ticker,
    s.action,
    s.target_from,
    s.target_to,
    s.rating_from,
    s.rating_to,
    s.time,
    s.company
FROM stock s
WHERE s.ticker = sqlc.arg('ticker')
LIMIT 1;


-- name: GetStockRecommendation :many
SELECT 
    s.id,
    s.ticker,
    s.action,
    s.target_from,
    s.target_to,
    s.rating_from,
    s.rating_to,
    s.time,
    s.company
FROM stock_recommendation sr
join stock s on sr.stock_id = s.id
ORDER BY sr.final_score DESC
LIMIT sqlc.arg('limit');