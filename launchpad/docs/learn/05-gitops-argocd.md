# 5. GitOps with Argo CD

## What it is

GitOps means Git holds the desired state of the system and an agent in the cluster keeps
the cluster matching it. Argo CD is that agent: an `Application` says "render this path
of this repository at this revision, and apply it to this namespace". Argo CD then syncs,
reports health, and with `selfHeal` undoes manual changes.

## Why teams use it

Every change is a reviewed commit, so you get an audit trail and easy rollback (revert
the commit). The cluster pulls changes, so CI never needs cluster credentials.

## How Launchpad uses it

- The portal creates one `Application` per preview
  ([`internal/argocd/store.go`](../../api/internal/argocd/store.go)). The Application is
  also the preview's record: labels hold the service and kind, annotations hold owner,
  ref and expiry. No database.
- `syncPolicy.automated` with `prune` and `selfHeal`, plus retries, and the
  `resources-finalizer` so deleting the Application deletes what it deployed.
- An **ApplicationSet** with the **pull request generator**
  ([`argocd.yaml`](../../charts/launchpad/templates/argocd.yaml)) turns every open pull
  request labelled `preview` into an Application, tracks its newest commit, and removes
  it when the PR closes.
- An **AppProject** called `previews` is the guard rail: only this repository, only
  `preview-*` namespaces, only an allow-list of resource kinds.

## Try it

```bash
make argocd-password          # log in at http://argocd.localtest.me as admin
kubectl get applications -n argocd -l launchpad.dev/preview=true
kubectl get application -n argocd <name> -o yaml | less    # find the annotations the portal reads
```

1. Create a preview in the portal and watch it appear in Argo CD: the tree view shows
   every object it deployed.
2. Drift: `kubectl -n preview-<name> scale deploy/pyqvault --replicas=0`. Argo CD marks it
   OutOfSync, then self-heals back to 1.
3. Guard rail: edit an Application's destination namespace to `default`. Argo CD refuses
   it because the project does not allow that destination.
4. Pull request previews: open a PR in your repository, add the label `preview`, and wait
   about two minutes. `pyqvault-pr-<number>` appears in the portal.

## Check yourself

- Push-based (CI runs `kubectl apply`) vs pull-based (GitOps) deployment: trade-offs?
- What do sync, health, prune and self-heal mean?
- How would you promote a change from staging to production with GitOps?
- How do you keep secrets out of Git (Sealed Secrets, External Secrets Operator, SOPS)?
