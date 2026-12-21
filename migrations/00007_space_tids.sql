-- A shared space's TID names it in addresses, /spaces/<TID>, as the personal
-- space's key "self" does. The form that creates a shared space makes it.
-- +goose Up
ALTER TABLE spaces
    ADD COLUMN tid TEXT CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    ADD CONSTRAINT only_shared_spaces_have_a_tid CHECK ((kind = 'shared') = (tid IS NOT NULL)),
    ADD CONSTRAINT one_space_per_tid UNIQUE (tid);

-- +goose Down
ALTER TABLE spaces DROP COLUMN tid;
