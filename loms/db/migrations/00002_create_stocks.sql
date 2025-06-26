-- +goose Up
CREATE TABLE
    stocks (
        sku BIGINT PRIMARY KEY,
        total_count BIGINT NOT NULL,
        reserved BIGINT NOT NULL DEFAULT 0
    );

-- +goose Down
DROP TABLE stocks;