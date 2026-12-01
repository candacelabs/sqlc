-- name: DescribeSales :many
DESCRIBE sales;

-- name: DescribeFiltered :many
DESCRIBE SELECT * FROM sales WHERE sale_year = sqlc.arg(year);

-- name: SelectAdjusted :many
SELECT s.* EXCLUDE (note) REPLACE (s.units * 2 AS units)
FROM sales AS s;

-- name: SelectJoined :many
SELECT * EXCLUDE (s.note, d.sale_year) RENAME (s.sale_year AS year)
FROM sales AS s JOIN details AS d ON s.sale_year = d.sale_year;

-- name: SelectPatterns :many
SELECT COLUMNS('^sale_(.*)$') AS '\1', COLUMNS(['units', 'region'])
FROM sales;

-- name: SelectFilteredColumns :many
SELECT COLUMNS(lambda name: name LIKE '%e%')
FROM sales;

-- name: SelectComputedColumns :one
SELECT min(COLUMNS(* EXCLUDE (region, note))) AS "min_\0"
FROM sales
WHERE COLUMNS('^(sale_year|units)$') >= sqlc.arg(min_value)::INTEGER;

-- name: PivotSales :many
PIVOT sales ON sale_year IN (2024 AS y24, 2025 AS y25)
USING sum(units) AS total, count(*) AS count
GROUP BY region;

-- name: PivotYears :many
SELECT * FROM sales PIVOT (max(units) FOR sale_year IN (2024, 2025) GROUP BY region);

-- name: PivotEnum :many
PIVOT sales ON sale_year IN reporting_years USING sum(units) GROUP BY region;

-- name: PivotLiteralQuery :many
PIVOT sales ON sale_year IN (SELECT 2025 UNION ALL SELECT 2024)
USING count(*) GROUP BY region;

-- name: PivotColumn :many
SELECT region, p.y24_total
FROM (
  PIVOT sales ON sale_year IN (2024 AS y24)
  USING sum(units) AS total GROUP BY region
) AS p;

-- name: PivotDynamic :many
PIVOT sales ON sale_year USING sum(units) GROUP BY region;

-- name: PivotDynamicFromCTE :many
WITH p AS (
  PIVOT sales ON sale_year USING count(*) GROUP BY region
)
SELECT * FROM p;

-- name: SelectUnpacked :one
SELECT coalesce(UNPACK(COLUMNS('^(sale_year|units)$'))) AS chosen
FROM sales
LIMIT 1;

-- name: SelectColumnByIndex :many
SELECT COLUMNS(lambda name, idx: idx = 2)
FROM sales;
