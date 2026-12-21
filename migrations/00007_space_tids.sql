-- Why: a shared space's TID is its key in addresses, /spaces/<TID>. The form
-- that creates a shared space makes it, so the column has no default.
-- +goose Up
ALTER TABLE spaces
    ADD COLUMN tid TEXT CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    ADD CONSTRAINT only_shared_spaces_have_a_tid CHECK ((kind = 'shared') = (tid IS NOT NULL)),
    ADD CONSTRAINT one_space_per_tid UNIQUE (tid);

-- +goose Down
ALTER TABLE spaces DROP COLUMN tid;
