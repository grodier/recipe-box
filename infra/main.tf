resource "render_postgres" "db" {
  name          = "recipebox-db"
  plan          = "basic_256mb"
  region        = "virginia"
  version       = "17" # matches compose.yml and CI
  database_name = "recipebox"

  # No external access: only services on Render's private network connect.
  ip_allow_list = []

  lifecycle {
    prevent_destroy = true
  }
}

resource "render_web_service" "app" {
  name   = "recipebox"
  plan   = "starter"
  region = "virginia"

  runtime_source = {
    image = {
      image_url = "ghcr.io/grodier/recipe-box"
      tag       = "main"
    }
  }

  health_check_path = "/healthcheck"

  # One command (the image has no shell): apply the migrations. If it fails,
  # the deploy fails and the old version keeps serving.
  pre_deploy_command = "/www migrate"

  # Matches the 30-second graceful shutdown in internal/server/server.go.
  max_shutdown_delay_seconds = 30

  env_vars = {
    RECIPEBOX_ENV = { value = "production" }
    # Internal connections support TLS, so lib/pq's default sslmode=require
    # works and never falls back to plaintext.
    RECIPEBOX_DB_DSN = { value = sensitive(render_postgres.db.connection_info.internal_connection_string) }
    # Requests come through Cloudflare, then Render's proxy, and each appends
    # one X-Forwarded-For entry; see ADR 0002 and README.md.
    RECIPEBOX_PROXY_HOPS = { value = "2" }
    # Render routes to PORT; the app listens on RECIPEBOX_PORT.
    RECIPEBOX_PORT = { value = "8080" }
    PORT           = { value = "8080" }
  }

  lifecycle {
    ignore_changes = [
      # Deploys (the deploy workflow) set the image by digest; apply must
      # never roll them back.
      runtime_source.image,
      # Set in Render's dashboard, so the household's emails stay out of this
      # public repository and the state; see README.md.
      env_vars["RECIPEBOX_SIGNUP_EMAILS"],
    ]
  }
}
