-- name: GetStocks :many
SELECT 
    pte.id,
    pte.ticker_id,
    pte.action,
    pte.target_from,
    pte.target_to,
    pte.rating_from,
    pte.rating_to,
    pte.time,
    t.symbol,
    c.name as company_name
FROM price_target_event pte
INNER JOIN ticker t ON pte.ticker_id = t.id
INNER JOIN company c ON t.company_id = c.id
WHERE 
    (sqlc.narg('cursor')::int IS NULL OR pte.id > sqlc.narg('cursor')::int)
    AND (sqlc.narg('search_text')::text IS NULL OR 
         c.name ILIKE '%' || sqlc.narg('search_text')::text || '%' OR 
         t.symbol ILIKE '%' || sqlc.narg('search_text')::text || '%')
    AND (sqlc.narg('company_name')::text IS NULL OR c.name ILIKE '%' || sqlc.narg('company_name')::text || '%')
    AND (sqlc.narg('symbol')::text IS NULL OR t.symbol ILIKE '%' || sqlc.narg('symbol')::text || '%')
    AND (sqlc.narg('action')::action_type IS NULL OR pte.action = sqlc.narg('action')::action_type)
    AND (sqlc.narg('rating_from')::rating_type IS NULL OR pte.rating_from = sqlc.narg('rating_from')::rating_type)
    AND (sqlc.narg('rating_to')::rating_type IS NULL OR pte.rating_to = sqlc.narg('rating_to')::rating_type)
ORDER BY pte.id ASC
LIMIT sqlc.arg('limit');
