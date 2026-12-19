locals {
  chart_versions = {
    envoy_gateway         = "1.10.1"
    argo_cd               = "10.20.12" # Argo CD v3.6.6
    kube_prometheus_stack = "96.8.2"
  }
  local_images = [
    "ghcr.io/yashasvirasmit/launchpad:${var.launchpad_image_tag}",
    "ghcr.io/yashasvirasmit/pyqvault:main",
  ]
}

# Envoy Gateway: the Gateway API implementation that routes all HTTP traffic.
resource "helm_release" "envoy_gateway" {
  name       = "envoy-gateway"
  namespace  = kubernetes_namespace_v1.platform["envoy-gateway-system"].metadata[0].name
  repository = "oci://docker.io/envoyproxy"
  chart      = "gateway-helm"
  version    = local.chart_versions.envoy_gateway
  timeout    = 600
}

# Argo CD: GitOps. Deploys every preview from git and reports its health.
resource "helm_release" "argo_cd" {
  name       = "argocd"
  namespace  = kubernetes_namespace_v1.platform["argocd"].metadata[0].name
  repository = "https://argoproj.github.io/argo-helm"
  chart      = "argo-cd"
  version    = local.chart_versions.argo_cd
  timeout    = 600

  values = [yamlencode({
    dex           = { enabled = false } # no single sign-on locally; log in as admin
    notifications = { enabled = false }
    configs = {
      params = {
        # TLS ends at the gateway (plain HTTP on a laptop), so the server itself serves HTTP.
        "server.insecure" = true
      }
      cm = {
        # Check git for changes every minute instead of every three.
        "timeout.reconciliation" = "60s"
      }
    }
  })]
}

# Prometheus, Alertmanager and Grafana, wired to pick up ServiceMonitors, rules and
# dashboards from every namespace.
resource "helm_release" "monitoring" {
  count = var.monitoring_enabled ? 1 : 0

  name       = "monitoring"
  namespace  = kubernetes_namespace_v1.platform["monitoring"].metadata[0].name
  repository = "https://prometheus-community.github.io/helm-charts"
  chart      = "kube-prometheus-stack"
  version    = local.chart_versions.kube_prometheus_stack
  timeout    = 900

  values = [yamlencode({
    fullnameOverride = "monitoring"
    # kind runs these control-plane parts bound to localhost, so they cannot be scraped.
    kubeEtcd              = { enabled = false }
    kubeControllerManager = { enabled = false }
    kubeScheduler         = { enabled = false }
    kubeProxy             = { enabled = false }
    # Docker Desktop's file system does not support the host root mount node-exporter wants.
    prometheus-node-exporter = { hostRootFsMount = { enabled = false } }
    prometheus = {
      prometheusSpec = {
        retention                               = "3d"
        serviceMonitorSelectorNilUsesHelmValues = false
        podMonitorSelectorNilUsesHelmValues     = false
        ruleSelectorNilUsesHelmValues           = false
        resources = {
          requests = { cpu = "100m", memory = "400Mi" }
          limits   = { memory = "1Gi" }
        }
      }
    }
    grafana = {
      fullnameOverride = "grafana"
      adminPassword    = var.grafana_admin_password
      sidecar = {
        dashboards = { searchNamespace = "ALL" }
      }
    }
  })]
}

# Put locally built images into the kind node, so nothing has to be published first.
resource "terraform_data" "load_images" {
  count = var.load_local_images ? 1 : 0

  triggers_replace = [kind_cluster.this.id, local.local_images]

  provisioner "local-exec" {
    command = join(" && ", [for img in local.local_images : "kind load docker-image ${img} --name ${var.cluster_name}"])
  }
}

# Launchpad itself, plus the Gateway, Argo CD project, pull request ApplicationSet and
# monitoring rules (see launchpad/charts/launchpad).
resource "helm_release" "launchpad" {
  name      = "launchpad"
  namespace = kubernetes_namespace_v1.platform["launchpad"].metadata[0].name
  chart     = "${path.module}/../charts/launchpad"
  timeout   = 300

  values = [yamlencode({
    image      = { tag = var.launchpad_image_tag }
    baseDomain = var.base_domain
    publicPort = var.http_port
    repo = {
      owner            = var.repo_owner
      name             = var.repo_name
      revisionOverride = var.git_revision
    }
    portal     = { githubTokenSecret = var.github_token == "" ? "" : "github-token" }
    monitoring = { enabled = var.monitoring_enabled }
    toolRoutes = {
      grafana    = { enabled = var.monitoring_enabled }
      prometheus = { enabled = var.monitoring_enabled }
    }
  })]

  depends_on = [
    helm_release.envoy_gateway,
    helm_release.argo_cd,
    helm_release.monitoring,
    terraform_data.load_images,
    kubernetes_secret_v1.github_token,
  ]
}
