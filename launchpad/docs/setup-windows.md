# Set up a Windows laptop

Launchpad runs inside WSL2 (a real Linux kernel inside Windows) with Docker Desktop. This
is the setup most companies give developers on Windows, so it is worth learning anyway.
Plan for 30 to 45 minutes, most of it downloads.

## 1. WSL2 and Ubuntu

Open **PowerShell as Administrator** and run:

```powershell
wsl --install -d Ubuntu-24.04
```

Restart when asked. Ubuntu opens and asks for a Linux user name and password (they do
not need to match Windows).

Give WSL enough memory: create `C:\Users\<you>\.wslconfig` with

```ini
[wsl2]
memory=10GB
processors=4
```

then run `wsl --shutdown` in PowerShell and reopen Ubuntu.

## 2. Docker Desktop

Install [Docker Desktop](https://www.docker.com/products/docker-desktop/). In
**Settings > General**, keep "Use the WSL 2 based engine" on. In **Settings > Resources >
WSL integration**, turn on Ubuntu-24.04. Check from Ubuntu:

```bash
docker run --rm hello-world
```

## 3. Tools (inside Ubuntu)

```bash
sudo apt-get update && sudo apt-get install -y make git curl unzip python3

# kubectl
curl -fsSLo kubectl "https://dl.k8s.io/release/$(curl -fsSL https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install kubectl /usr/local/bin && rm kubectl

# kind
curl -fsSLo kind https://github.com/kubernetes-sigs/kind/releases/download/v0.33.0/kind-linux-amd64
sudo install kind /usr/local/bin && rm kind

# helm
curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-4 | bash

# terraform (HashiCorp's apt repository)
wget -O- https://apt.releases.hashicorp.com/gpg | sudo gpg --dearmor -o /usr/share/keyrings/hashicorp.gpg
echo "deb [signed-by=/usr/share/keyrings/hashicorp.gpg] https://apt.releases.hashicorp.com $(lsb_release -cs) main" \
  | sudo tee /etc/apt/sources.list.d/hashicorp.list
sudo apt-get update && sudo apt-get install -y terraform

# Go and Node, for `make dev` and `make test`. Ubuntu's Go is older, but it downloads the
# exact version go.mod asks for (1.27) the first time you build.
sudo apt-get install -y golang-go
curl -fsSL https://deb.nodesource.com/setup_24.x | sudo -E bash - && sudo apt-get install -y nodejs
source ~/.bashrc
```

Check everything:

```bash
docker version && kind version && kubectl version --client && helm version && terraform version && go version && node --version
```

## 4. Clone inside Linux, not on C:

Keep the code in your Linux home folder. Files under `/mnt/c` are much slower and
confuse file watchers.

```bash
cd ~ && git clone https://github.com/YashasviRasmit/bupyqs.git
cd bupyqs/launchpad
make up
```

Open http://launchpad.localtest.me in your normal Windows browser. WSL2 forwards
`localhost` ports to Windows automatically.

To edit in VS Code, install the "WSL" extension, then run `code .` from Ubuntu.

## Troubleshooting

| Problem | Fix |
|---------|-----|
| `make up` says port 80 is in use | Another program (IIS, Skype, another web server) owns it. Create `terraform/terraform.tfvars` with `http_port = 8080` and use `:8080` in the URLs. |
| Pods stay `Pending`, or the laptop slows down | Not enough memory. Raise `memory` in `.wslconfig`, or set `monitoring_enabled = false` in `terraform.tfvars` to drop Prometheus and Grafana (saves about 1.5 GB). |
| `Cannot connect to the Docker daemon` | Start Docker Desktop and check WSL integration is on for Ubuntu. |
| A preview stays `Progressing` | Open Argo CD, click the application, and read the event on the red resource. `ImagePullBackOff` on a PR preview means CI has not pushed that commit's image yet, or the GHCR package is private (see the roadmap, step 1). |
| Start over | `make down`, then `make up`. |
