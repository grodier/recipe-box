-- Accounts and their sign-in methods. A method is identified by its kind and
-- subject, so Apple, Google and atproto can later join an account with no
-- password.
-- +goose Up
CREATE TABLE accounts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL CHECK (btrim(name) <> '' AND char_length(name) <= 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sign_in_methods (
    kind          TEXT NOT NULL CHECK (kind <> ''),
    subject       TEXT NOT NULL CHECK (subject <> ''),
    account_id    UUID NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    password_hash TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, subject),
    -- The subject of an email method is the trimmed, lowercased address, so
    -- the same address in another letter case is the same method.
    CONSTRAINT email_method CHECK (
        kind <> 'email'
        OR (subject = lower(btrim(subject)) AND password_hash IS NOT NULL)
    )
);

CREATE INDEX sign_in_methods_account_id_idx ON sign_in_methods (account_id);

-- +goose Down
DROP TABLE sign_in_methods;
DROP TABLE accounts;
