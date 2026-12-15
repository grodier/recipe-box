package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/password"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

const kindEmail = "email"

type AccountStore struct {
	DB *sql.DB
}

// CreateWithPassword creates an account, its email sign-in method and its
// personal space, and returns the account's ID, or account.ErrDuplicateEmail
// if the email has an account already.
func (s *AccountStore) CreateWithPassword(ctx context.Context, name, email, pw string) (string, error) {
	hash, err := password.Hash(pw)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	if err := tx.QueryRowContext(ctx, `INSERT INTO accounts (name) VALUES ($1) RETURNING id`, name).Scan(&id); err != nil {
		return "", fmt.Errorf("insert account: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO sign_in_methods (kind, subject, account_id, password_hash) VALUES ($1, $2, $3, $4)`,
		kindEmail, account.EmailSubject(email), id, hash)
	if pq.As(err, pqerror.UniqueViolation) != nil {
		return "", account.ErrDuplicateEmail
	}
	if err != nil {
		return "", fmt.Errorf("insert sign-in method: %w", err)
	}
	if err := createPersonalSpace(ctx, tx, id); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

// Authenticate returns the account that signs in with email and pw, or
// account.ErrWrongEmailOrPassword.
func (s *AccountStore) Authenticate(ctx context.Context, email, pw string) (account.Account, error) {
	var a account.Account
	var hash string
	err := s.DB.QueryRowContext(ctx, `
		SELECT a.id, a.name, m.password_hash
		FROM sign_in_methods m JOIN accounts a ON a.id = m.account_id
		WHERE m.kind = $1 AND m.subject = $2`,
		kindEmail, account.EmailSubject(email)).Scan(&a.ID, &a.Name, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return account.Account{}, account.ErrWrongEmailOrPassword
	}
	if err != nil {
		return account.Account{}, err
	}

	ok, err := password.Verify(pw, hash)
	if err != nil {
		return account.Account{}, fmt.Errorf("verify password for account %s: %w", a.ID, err)
	}
	if !ok {
		return account.Account{}, account.ErrWrongEmailOrPassword
	}
	return a, nil
}

// Get returns the account with id, or account.ErrNotFound.
func (s *AccountStore) Get(ctx context.Context, id string) (account.Account, error) {
	a := account.Account{ID: id}
	err := s.DB.QueryRowContext(ctx, `SELECT name FROM accounts WHERE id = $1`, id).Scan(&a.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return account.Account{}, account.ErrNotFound
	}
	return a, err
}
