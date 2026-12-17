-- Recipes: a title and an optional link, in one space, keyed like an atproto
-- record by author, type and TID.
-- +goose Up
CREATE TABLE recipes (
    space_id   UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    -- Made by the client when it opens the form, so a repeat save is spotted.
    tid        TEXT NOT NULL CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    author_id  UUID NOT NULL,
    title      TEXT NOT NULL CHECK (btrim(title) <> '' AND char_length(title) <= 200),
    -- An http or https address, or NULL for a recipe without a link.
    link       TEXT CHECK (char_length(link) <= 2000),
    -- Recipes sort by this, never by TID: a client's clock can be wrong.
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT one_recipe_per_tid_in_a_space PRIMARY KEY (space_id, tid),
    -- The author must be a member of the space: a member can't be removed
    -- while their recipes are still in it.
    CONSTRAINT author_is_a_member
        FOREIGN KEY (space_id, author_id) REFERENCES space_members (space_id, account_id)
);

-- +goose Down
DROP TABLE recipes;
