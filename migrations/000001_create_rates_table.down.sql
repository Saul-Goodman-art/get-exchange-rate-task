-- Drop indexes first
DROP INDEX IF EXISTS idx_rates_created_at;
DROP INDEX IF EXISTS idx_rates_timestamp;

-- Drop the table
DROP TABLE IF EXISTS rates;