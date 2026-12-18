-- Only http and https links, so a writer that skips recipe.ParseLink can't
-- store a javascript: link.
-- +goose Up
ALTER TABLE recipes
    ADD CONSTRAINT link_is_http_or_https CHECK (link ~* '^https?://');

-- +goose Down
ALTER TABLE recipes DROP CONSTRAINT link_is_http_or_https;
