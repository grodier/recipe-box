-- +goose Up
CREATE TABLE cooks (
    space_id   UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    -- Made by the client when it opens the form, so a repeat save is spotted.
    tid        TEXT NOT NULL CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    author_id  UUID NOT NULL,
    recipe_tid TEXT NOT NULL,
    cooked_on  DATE NOT NULL,
    changes    TEXT CHECK (btrim(changes) <> '' AND char_length(changes) <= 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT one_cook_per_tid_in_a_space PRIMARY KEY (space_id, tid),
    CONSTRAINT cook_author_is_a_member
        FOREIGN KEY (space_id, author_id) REFERENCES space_members (space_id, account_id),
    CONSTRAINT recipe_is_in_the_cooks_space
        FOREIGN KEY (space_id, recipe_tid) REFERENCES recipes (space_id, tid)
);

CREATE INDEX cooks_recipe_idx ON cooks (space_id, recipe_tid);

-- Who cooked. The app requires at least one person; no rule here does.
CREATE TABLE cooked_by (
    -- Deleted with the space directly. Through cooks alone, the member rule
    -- below would stop the space being deleted.
    space_id   UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    cook_tid   TEXT NOT NULL,
    account_id UUID NOT NULL,
    PRIMARY KEY (space_id, cook_tid, account_id),
    FOREIGN KEY (space_id, cook_tid) REFERENCES cooks (space_id, tid) ON DELETE CASCADE,
    CONSTRAINT cooked_by_a_member
        FOREIGN KEY (space_id, account_id) REFERENCES space_members (space_id, account_id)
);

-- +goose Down
DROP TABLE cooked_by;
DROP TABLE cooks;
