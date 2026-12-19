locals {
  # Namespaces whose HTTPRoutes may attach to the shared Gateway.
  platform_namespaces = {
    "launchpad"            = { pod_security = "restricted" }
    "argocd"               = { pod_security = "baseline" }
    "monitoring"           = { pod_security = "privileged" } # node-exporter needs host access
    "envoy-gateway-system" = { pod_security = "baseline" }
  }
}

resource "kubernetes_namespace_v1" "platform" {
  for_each = local.platform_namespaces

  metadata {
    name = each.key
    labels = {
      "launchpad.dev/gateway-access"       = "true"
      "pod-security.kubernetes.io/enforce" = each.value.pod_security
      "app.kubernetes.io/part-of"          = "launchpad"
    }
  }
}

locals {
  # Whether a token was given is not secret, and Terraform refuses sensitive values in for_each.
  github_token_set = nonsensitive(var.github_token != "")
}

# The same token serves Argo CD's pull request generator (argocd namespace) and the portal.
resource "kubernetes_secret_v1" "github_token" {
  for_each = local.github_token_set ? toset(["argocd", "launchpad"]) : toset([])

  metadata {
    name      = "github-token"
    namespace = kubernetes_namespace_v1.platform[each.key].metadata[0].name
  }
  data = {
    token = var.github_token
  }
}
