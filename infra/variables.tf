variable "cloudflare_account_id" {
  description = "Cloudflare account ID that holds the R2 buckets (TF_VAR_cloudflare_account_id)."
  type        = string
  # Kept in a repository secret, so plans don't print it.
  sensitive = true
}

variable "backup_r2_access_key_id" {
  description = "Access Key ID of the recipebox-backups R2 token, which can only read and write the recipebox-backups bucket."
  type        = string
  sensitive   = true
}

variable "backup_r2_secret_access_key" {
  description = "Secret Access Key of the recipebox-backups R2 token."
  type        = string
  sensitive   = true
}
