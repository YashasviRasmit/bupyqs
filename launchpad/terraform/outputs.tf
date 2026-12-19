locals {
  port_suffix = var.http_port == 80 ? "" : ":${var.http_port}"
}

output "portal_url" {
  description = "Launchpad portal."
  value       = "http://launchpad.${var.base_domain}${local.port_suffix}"
}

output "argocd_url" {
  description = "Argo CD. User admin; get the password with the command in argocd_password_command."
  value       = "http://argocd.${var.base_domain}${local.port_suffix}"
}

output "argocd_password_command" {
  value = "kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d"
}

output "grafana_url" {
  description = "Grafana (user admin, password from grafana_admin_password)."
  value       = var.monitoring_enabled ? "http://grafana.${var.base_domain}${local.port_suffix}" : "monitoring disabled"
}

output "kube_context" {
  description = "kubectl context for this cluster."
  value       = kind_cluster.this.context_name
}
