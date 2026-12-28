-- +goose Up
-- Why: browsers send a line break as two characters, and the form's limit
-- counts it as one.
ALTER TABLE recipes
    DROP CONSTRAINT recipes_description_check,
    ADD CONSTRAINT recipes_description_check
        CHECK (btrim(description) <> '' AND char_length(replace(description, E'\r\n', E'\n')) <= 1000);
ALTER TABLE reactions
    DROP CONSTRAINT reactions_note_check,
    ADD CONSTRAINT reactions_note_check
        CHECK (btrim(note) <> '' AND char_length(replace(note, E'\r\n', E'\n')) <= 2000);

-- +goose Down
-- Why: NOT VALID, because text saved since may be over the old limits.
ALTER TABLE recipes
    DROP CONSTRAINT recipes_description_check,
    ADD CONSTRAINT recipes_description_check
        CHECK (btrim(description) <> '' AND char_length(description) <= 1000) NOT VALID;
ALTER TABLE reactions
    DROP CONSTRAINT reactions_note_check,
    ADD CONSTRAINT reactions_note_check
        CHECK (btrim(note) <> '' AND char_length(note) <= 2000) NOT VALID;
