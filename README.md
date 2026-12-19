# bupyqs

This repository holds two things:

- **PYQ Vault** (the repository root): previous-year question papers for Bennett
  University B.Tech CSE, sorted by year, semester and subject. Live at
  [bupyqs.vercel.app](https://bupyqs.vercel.app). Plain HTML, CSS and JavaScript; papers in
  [`papers/`](papers), the index in [`data.js`](data.js).
- **[Launchpad](launchpad/README.md)**: a self-service internal developer platform that
  gives every branch and pull request of PYQ Vault its own preview environment on
  Kubernetes. Built with Go, React, Kubernetes (kind), Helm, Argo CD, Envoy Gateway,
  Terraform, Prometheus, Grafana and GitHub Actions. Start with
  [launchpad/README.md](launchpad/README.md).

## Add a paper to PYQ Vault

Drop the PDF in `papers/`, list it in `data.js`, and open a pull request. CI checks that
every listed paper exists and is a real PDF. Add the `preview` label to see your change
running before it merges.
