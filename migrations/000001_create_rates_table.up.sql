-- Create the rates table to store exchange rate history
CREATE TABLE IF NOT EXISTS rates (
                                     id BIGSERIAL PRIMARY KEY,
                                     ask DOUBLE PRECISION NOT NULL,
                                     bid DOUBLE PRECISION NOT NULL,
                                     timestamp TIMESTAMPTZ NOT NULL,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

-- Create index on timestamp for efficient time-based queries
CREATE INDEX IF NOT EXISTS idx_rates_timestamp ON rates(timestamp DESC);

-- Create index on created_at for cleanup operations
CREATE INDEX IF NOT EXISTS idx_rates_created_at ON rates(created_at);