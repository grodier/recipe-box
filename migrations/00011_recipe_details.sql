-- +goose Up
ALTER TABLE recipes
    ADD COLUMN image TEXT CHECK (image ~* '^https?://' AND char_length(image) <= 2008),
    ADD COLUMN description TEXT CHECK (btrim(description) <> '' AND char_length(description) <= 1000);

-- +goose Down
ALTER TABLE recipes DROP COLUMN image, DROP COLUMN description;
