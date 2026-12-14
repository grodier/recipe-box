-- Spaces and their members. Every account has one personal space, with the
-- account as its only member; shared spaces arrive in a later slice.
-- +goose Up
CREATE TABLE spaces (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind       TEXT NOT NULL CHECK (kind IN ('personal', 'shared')),
    -- A personal space's owner; NULL for a shared space.
    owner_id   UUID REFERENCES accounts (id) ON DELETE CASCADE,
    -- A shared space's name; NULL for a personal space, which is shown as
    -- "Personal" and can't be renamed.
    name       TEXT CHECK (btrim(name) <> '' AND char_length(name) <= 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT personal_space_has_owner_and_no_name CHECK (
        (kind = 'personal' AND owner_id IS NOT NULL AND name IS NULL)
        OR (kind = 'shared' AND owner_id IS NULL AND name IS NOT NULL)
    ),
    CONSTRAINT one_personal_space_per_account UNIQUE (owner_id),
    UNIQUE (id, kind),
    UNIQUE (id, owner_id)
);

-- personal_owner_id is set only for a personal space, and must be that
-- space's owner, so a personal space's only possible member is its owner.
CREATE TABLE space_members (
    space_id          UUID NOT NULL,
    space_kind        TEXT NOT NULL,
    account_id        UUID NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    personal_owner_id UUID GENERATED ALWAYS AS (
        CASE WHEN space_kind = 'personal' THEN account_id END
    ) STORED,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (space_id, account_id),
    FOREIGN KEY (space_id, space_kind) REFERENCES spaces (id, kind) ON DELETE CASCADE,
    CONSTRAINT personal_space_member_is_its_owner
        FOREIGN KEY (space_id, personal_owner_id) REFERENCES spaces (id, owner_id) ON DELETE CASCADE
);

CREATE INDEX space_members_account_id_idx ON space_members (account_id);

WITH personal AS (
    INSERT INTO spaces (kind, owner_id)
    SELECT 'personal', id FROM accounts
    RETURNING id, owner_id
)
INSERT INTO space_members (space_id, space_kind, account_id)
SELECT id, 'personal', owner_id FROM personal;

-- +goose Down
DROP TABLE space_members;
DROP TABLE spaces;
