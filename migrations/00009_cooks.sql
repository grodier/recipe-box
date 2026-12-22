-- +goose Up
CREATE TABLE cooks (
    space_id   UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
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

-- +goose Down
DROP TABLE cooks;
