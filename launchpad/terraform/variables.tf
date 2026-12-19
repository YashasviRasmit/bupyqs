variable "cluster_name" {
  description = "Name of the kind cluster."
  type        = string
  default     = "launchpad"
}

variable "node_image" {
  description = "kind node image (Kubernetes version). Pinned by digest so every laptop runs the same Kubernetes."
  type        = string
  default     = "kindest/node:v1.37.0@sha256:a1ed56cfb0e7b93589bdf97c8cd566405a265939e3620fc4f5de89adff580ae5"
}

variable "http_port" {
  description = "Port on your laptop for the portal, the tools and every preview. Use 8080 if something already listens on 80."
  type        = number
  default     = 80
}

variable "base_domain" {
  description = "Domain for every hostname. *.localtest.me resolves to 127.0.0.1, so no hosts-file edits are needed."
  type        = string
  default     = "localtest.me"
}

variable "repo_owner" {
  description = "GitHub owner of the repository Argo CD deploys previews from."
  type        = string
  default     = "YashasviRasmit"
}

variable "repo_name" {
  description = "GitHub repository Argo CD deploys previews from."
  type        = string
  default     = "bupyqs"
}

variable "git_revision" {
  description = "Git revision for previews of main and for the platform chart. Set it to a branch name to try the platform before it is merged."
  type        = string
  default     = ""
}

variable "github_token" {
  description = "Optional GitHub token (read access to public repositories is enough). Raises the API limit from 60 to 5,000 requests an hour."
  type        = string
  default     = ""
  sensitive   = true
}

variable "load_local_images" {
  description = "Build-free local workflow: load images built with `make images` into kind instead of pulling them from GHCR."
  type        = bool
  default     = true
}

variable "launchpad_image_tag" {
  description = "Tag of the Launchpad portal image."
  type        = string
  default     = "main"
}

variable "monitoring_enabled" {
  description = "Install Prometheus, Grafana and Alertmanager (about 1.5 GB of memory)."
  type        = bool
  default     = true
}

variable "grafana_admin_password" {
  description = "Grafana admin password. Local only; change it if the cluster is reachable by anyone else."
  type        = string
  default     = "launchpad"
  sensitive   = true
}
