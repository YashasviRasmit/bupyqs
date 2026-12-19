# 2. Kubernetes

## What it is

Kubernetes runs containers across machines and keeps them in the state you declare. You
describe *what* you want (three copies of this image, reachable on this port) as objects;
controllers keep making reality match. kind runs a whole cluster inside one Docker
container, which is how Launchpad gets real Kubernetes on a laptop.

## Why teams use it

Self-healing, rolling updates, service discovery, resource limits and one API for
everything. It is the common platform almost every DevOps job description mentions.

## How Launchpad uses it

Each preview is a set of objects in its own **namespace** (see
[`charts/preview-app/templates`](../../charts/preview-app/templates)):

| Object | Job |
|--------|-----|
| Namespace | Isolation and cleanup boundary; carries the Pod Security level |
| Deployment | Keeps the pod running; rolls out new versions |
| Service | Stable name and IP in front of the pods |
| HTTPRoute | Hostname routing (guide 4) |
| ResourceQuota, LimitRange | Caps CPU and memory per preview |
| NetworkPolicy | Who may connect |
| ServiceMonitor | Tells Prometheus to scrape it (guide 8) |

The Deployment has a **readiness probe** (send traffic only when ready) and a **liveness
probe** (restart when stuck), both on `/healthz`, plus requests and limits.

## Try it

```bash
kubectl get nodes
kubectl get ns
make smoke                                     # creates and deletes a preview
# create one in the portal, then:
kubectl get all -n preview-<name>
kubectl describe pod -n preview-<name>         # read the Events at the bottom
kubectl logs -n preview-<name> deploy/<service> -c app
kubectl delete pod -n preview-<name> --all     # watch it come back: kubectl get pods -n preview-<name> -w
kubectl get resourcequota,limitrange,networkpolicy -n preview-<name>
```

Break it on purpose: `kubectl -n preview-<name> set image deploy/pyqvault app=nginx:does-not-exist`.
Watch `ImagePullBackOff`, then watch Argo CD put it back (guide 5).

## Check yourself

- Pod vs Deployment vs ReplicaSet? What happens during a rolling update?
- Service types (ClusterIP, NodePort, LoadBalancer)? Which one does Envoy use here, and why?
- Readiness vs liveness vs startup probes?
- Requests vs limits; what happens when a container exceeds its memory limit (OOMKilled)?
- How would you debug a pod stuck in `CrashLoopBackOff`?
