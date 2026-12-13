#!/bin/bash
# Runs at every cloud session start, resume, clear and compact. Updates the
# agent skills and starts the test database, and says so when either fails,
# because a silent failure leaves the session on stale skills or skipped
# database tests.
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

cd "${CLAUDE_PROJECT_DIR:-.}"

# Agent skills: the environment's setup script installs them in
# ~/.claude/agent-skills, but only when a container is built fresh.
skills="$HOME/.claude/agent-skills"
link=$(readlink "$HOME/.claude/skills/build" 2>/dev/null || true)
if [ -z "$link" ] || [ "${link#"$skills"/}" != "$link" ]; then
  if [ -d "$skills/.git" ]; then
    if ! out=$(timeout 30 git -C "$skills" pull -q --ff-only 2>&1); then
      echo "Warning: the agent skills in $skills didn't update, so this session may run old versions ($(git -C "$skills" log -1 --format='%h from %cs')): $out"
    fi
  elif ! out=$(timeout 60 git clone -q --depth 1 https://github.com/grodier/agent-skills "$skills" 2>&1); then
    echo "Warning: couldn't install the agent skills, so /build, /review and /retro are missing: $out"
  fi
  if [ -d "$skills/skills" ]; then
    mkdir -p "$HOME/.claude/skills"
    ln -sfn "$skills"/skills/* "$HOME/.claude/skills/"
  fi
fi

# Test database: Postgres from the container, with the role and databases that
# .env.example names.
if command -v pg_ctlcluster >/dev/null; then
  if ! pg_lsclusters -h | awk '$4 == "online"' | grep -q .; then
    cluster=$(pg_lsclusters -h | awk 'NR == 1 {print $1, $2}')
    # shellcheck disable=SC2086
    pg_ctlcluster $cluster start >/dev/null || echo "Warning: Postgres didn't start, so make check skips the database tests."
  fi
  psql_as_postgres() { runuser -u postgres -- psql -qtAc "$1"; }
  if psql_as_postgres 'select 1' >/dev/null 2>&1; then
    psql_as_postgres "select 1 from pg_roles where rolname = 'recipebox'" | grep -q 1 ||
      psql_as_postgres "create role recipebox login password 'dev-password'"
    for db in recipebox_dev recipebox_test; do
      psql_as_postgres "select 1 from pg_database where datname = '$db'" | grep -q 1 ||
        runuser -u postgres -- createdb -O recipebox "$db"
    done
    if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
      {
        echo 'export RECIPEBOX_DB_DSN=postgres://recipebox:dev-password@localhost:5432/recipebox_dev?sslmode=disable'
        echo 'export RECIPEBOX_TEST_DB_DSN=postgres://recipebox:dev-password@localhost:5432/recipebox_test?sslmode=disable'
      } >> "$CLAUDE_ENV_FILE"
    fi
  fi
fi
