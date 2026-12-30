-- +goose Up
ALTER TABLE recipe_versions
    ADD COLUMN ingredients TEXT[] CHECK (
        array_to_string(ingredients, E'\n', '') !~ '(^|\n)\s*(\n|$)'
        AND array_to_string(ingredients, '') !~ '\n'
        AND char_length(array_to_string(ingredients, E'\n')) <= 10000
    ),
    ADD COLUMN steps TEXT[] CHECK (
        array_to_string(steps, E'\n', '') !~ '(^|\n)\s*(\n|$)'
        AND array_to_string(steps, '') !~ '\n'
        AND char_length(array_to_string(steps, E'\n')) <= 20000
    );

-- +goose Down
ALTER TABLE recipe_versions DROP COLUMN ingredients, DROP COLUMN steps;
