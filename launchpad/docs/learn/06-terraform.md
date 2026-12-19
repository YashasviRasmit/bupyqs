# 6. Terraform

## What it is

Terraform describes infrastructure as code: you write the resources you want in HCL,
`terraform plan` shows the difference from what exists, and `terraform apply` makes it
so. **Providers** teach Terraform about each system (AWS, Kubernetes, Helm, kind). The
**state** file records what Terraform created so it can update and destroy it later.

## Why teams use it

Repeatable environments, code review for infrastructure, and one tool across clouds. It
is the most requested infrastructure-as-code skill in DevOps job posts.

## How Launchpad uses it

[`terraform/`](../../terraform) builds the whole platform with one `apply`:

| File | What |
|------|------|
| [`versions.tf`](../../terraform/versions.tf) | Terraform and provider versions, pinned |
| [`cluster.tf`](../../terraform/cluster.tf) | The kind cluster with port 80 mapped; Kubernetes and Helm providers wired to its credentials |
| [`namespaces.tf`](../../terraform/namespaces.tf) | Platform namespaces with Pod Security labels |
| [`platform.tf`](../../terraform/platform.tf) | Helm releases: Envoy Gateway, Argo CD, kube-prometheus-stack, Launchpad, with pinned chart versions |
| [`variables.tf`](../../terraform/variables.tf), [`outputs.tf`](../../terraform/outputs.tf) | Inputs (ports, domain, token) and the URLs printed at the end |

`depends_on` orders things: Launchpad's chart needs the Gateway API, Argo CD and
Prometheus CRDs to exist first.

## Try it

```bash
cd launchpad/terraform
terraform plan                                   # nothing to do after make up
terraform state list
terraform output
terraform plan -var monitoring_enabled=false     # read what would be destroyed
cp terraform.tfvars.example terraform.tfvars     # change http_port, apply, see the plan
```

## Check yourself

- What is state, where should a team keep it (remote backend with locking, such as S3),
  and why must you never edit it by hand?
- `plan` vs `apply`; what is drift and how do you detect it?
- Modules: when would you split this into modules?
- Terraform vs Helm vs Argo CD: which owns what here, and why not use one for everything?
