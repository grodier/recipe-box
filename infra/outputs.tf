output "service_id" {
  description = "ID of the Render web service."
  value       = render_web_service.app.id
}

output "backup_job_id" {
  description = "ID of the Render cron job that backs up the database, for restores."
  value       = render_cron_job.backup.id
}

output "url" {
  description = "The service's onrender.com URL (the APP_URL variable)."
  value       = render_web_service.app.url
}
