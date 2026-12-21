-- Your default space is where new things go when a form doesn't start on
-- another space. NULL means Personal.
-- +goose Up
ALTER TABLE accounts
    ADD COLUMN default_space_id UUID,
    -- Why: only a member's space can be their default. Leaving it, or it
    -- being deleted, makes Personal the default again.
    ADD CONSTRAINT default_space_is_one_of_yours
        FOREIGN KEY (default_space_id, id) REFERENCES space_members (space_id, account_id)
        ON DELETE SET NULL (default_space_id);

ALTER TABLE spaces
    ADD CONSTRAINT space_name_length CHECK (char_length(name) <= 100);

-- +goose Down
ALTER TABLE spaces DROP CONSTRAINT space_name_length;
ALTER TABLE accounts DROP COLUMN default_space_id;
