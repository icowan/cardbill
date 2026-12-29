-- +goose Up
-- SQLite stores subscription states as TEXT and therefore needs no schema change.
SELECT 1;

-- +goose Down
SELECT 1;
