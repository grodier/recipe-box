-- +goose Up
CREATE TABLE reactions (
    space_id   UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    tid        TEXT NOT NULL CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    author_id  UUID NOT NULL,
    cook_tid   TEXT NOT NULL,
    stars      SMALLINT CHECK (stars BETWEEN 1 AND 5),
    note       TEXT CHECK (btrim(note) <> '' AND char_length(note) <= 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT reaction_has_stars_or_a_note CHECK (stars IS NOT NULL OR note IS NOT NULL),
    CONSTRAINT one_reaction_per_tid_in_a_space PRIMARY KEY (space_id, tid),
    CONSTRAINT one_reaction_per_person_on_a_cook UNIQUE (space_id, cook_tid, author_id),
    CONSTRAINT reaction_author_is_a_member
        FOREIGN KEY (space_id, author_id) REFERENCES space_members (space_id, account_id),
    CONSTRAINT cook_is_in_the_reactions_space
        FOREIGN KEY (space_id, cook_tid) REFERENCES cooks (space_id, tid)
);

INSERT INTO reactions (space_id, tid, author_id, cook_tid, note, created_at)
SELECT space_id, tid, author_id, tid, changes, created_at
FROM cooks
WHERE changes IS NOT NULL;

ALTER TABLE cooks DROP COLUMN changes;

-- +goose Down
ALTER TABLE cooks ADD COLUMN changes TEXT CHECK (btrim(changes) <> '' AND char_length(changes) <= 2000);

UPDATE cooks
SET changes = reactions.note
FROM reactions
WHERE reactions.space_id = cooks.space_id
    AND reactions.cook_tid = cooks.tid
    AND reactions.author_id = cooks.author_id;

DROP TABLE reactions;
