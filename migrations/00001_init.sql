-- Why: the first migration creates nothing, because tables arrive with the slices that use them.
-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;
