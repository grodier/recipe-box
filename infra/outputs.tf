output "service_id" {
  description = "ID of the Render web service (the RENDER_SERVICE_ID secret)."
  value       = render_web_service.app.id
}

output "backup_job_id" {
  description = "ID of the Render cron job that backs up the database (the RENDER_BACKUP_JOB_ID secret)."
  value       = render_cron_job.backup.id
}

output "url" {
  description = "The service's onrender.com URL."
  value       = render_web_service.app.url
}
