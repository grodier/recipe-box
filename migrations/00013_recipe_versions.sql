-- +goose Up
CREATE TABLE recipe_versions (
    space_id     UUID NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    tid          TEXT NOT NULL CHECK (tid ~ '^[234567a-j][234567a-z]{12}$'),
    author_id    UUID NOT NULL,
    recipe_tid   TEXT NOT NULL,
    replaces_tid TEXT,
    title        TEXT NOT NULL CHECK (btrim(title) <> '' AND char_length(title) <= 200),
    -- Why: 2,000 characters as typed, plus the https:// added to a link without one.
    link         TEXT CHECK (link ~* '^https?://' AND char_length(link) <= 2008),
    image        TEXT CHECK (image ~* '^https?://' AND char_length(image) <= 2008),
    -- Why: browsers send a line break as two characters; the form counts it as one.
    description  TEXT CHECK (btrim(description) <> '' AND char_length(replace(description, E'\r\n', E'\n')) <= 1000),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT one_version_per_tid_in_a_space PRIMARY KEY (space_id, tid),
    CONSTRAINT version_author_is_a_member
        FOREIGN KEY (space_id, author_id) REFERENCES space_members (space_id, account_id),
    CONSTRAINT recipe_is_in_the_versions_space
        FOREIGN KEY (space_id, recipe_tid) REFERENCES recipes (space_id, tid) ON DELETE CASCADE,
    -- Why: a first version replaces NULL, so this also refuses a second one.
    CONSTRAINT one_version_replaces_each UNIQUE NULLS NOT DISTINCT (space_id, recipe_tid, replaces_tid),
    UNIQUE (space_id, recipe_tid, tid),
    CONSTRAINT replaced_version_is_the_same_recipes
        FOREIGN KEY (space_id, recipe_tid, replaces_tid) REFERENCES recipe_versions (space_id, recipe_tid, tid),
    CONSTRAINT version_never_replaces_itself CHECK (replaces_tid <> tid)
);

INSERT INTO recipe_versions (space_id, tid, author_id, recipe_tid, title, link, image, description, created_at)
SELECT space_id, tid, author_id, tid, title, link, image, description, created_at
FROM recipes;

ALTER TABLE recipes
    DROP COLUMN title,
    DROP COLUMN link,
    DROP COLUMN image,
    DROP COLUMN description;

-- +goose Down
ALTER TABLE recipes
    ADD COLUMN title TEXT CHECK (btrim(title) <> '' AND char_length(title) <= 200),
    ADD COLUMN link TEXT CHECK (char_length(link) <= 2008),
    ADD COLUMN image TEXT CHECK (image ~* '^https?://' AND char_length(image) <= 2008),
    ADD COLUMN description TEXT
        CHECK (btrim(description) <> '' AND char_length(replace(description, E'\r\n', E'\n')) <= 1000),
    ADD CONSTRAINT link_is_http_or_https CHECK (link ~* '^https?://');

UPDATE recipes r
SET title = v.title, link = v.link, image = v.image, description = v.description
FROM recipe_versions v
WHERE v.space_id = r.space_id
    AND v.recipe_tid = r.tid
    AND NOT EXISTS (
        SELECT 1 FROM recipe_versions newer
        WHERE newer.space_id = v.space_id AND newer.recipe_tid = v.recipe_tid AND newer.replaces_tid = v.tid
    );

ALTER TABLE recipes ALTER COLUMN title SET NOT NULL;

DROP TABLE recipe_versions;
