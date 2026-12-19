import type { Config } from "../api";

const steps = [
  { title: "You open a pull request", body: "and add the preview label, or create a preview from this portal." },
  { title: "GitHub Actions builds the image", body: "runs the tests, scans it with Trivy, signs it with cosign and pushes it to GitHub Container Registry." },
  { title: "Argo CD notices the change", body: "and renders the preview-app Helm chart for that commit into a new namespace." },
  { title: "Kubernetes runs it", body: "with resource limits, a network policy and restricted pod security, behind Envoy Gateway." },
  { title: "Prometheus watches it", body: "and Grafana shows its traffic. Alerts fire if a preview fails or the janitor falls behind." },
  { title: "It cleans itself up", body: "when the pull request closes or the time to live runs out." },
];

export function Platform({ config }: { config: Config }) {
  const tools = [
    { name: "Argo CD", what: "GitOps deployments and sync status", url: config.links.argocd },
    { name: "Grafana", what: "Dashboards for previews and the portal", url: config.links.grafana },
    { name: "Prometheus", what: "Metrics and alert rules", url: config.links.prometheus },
    { name: "Source code", what: "Everything here is in one repository", url: config.links.repo },
  ];
  return (
    <section>
      <header className="page-head">
        <div>
          <h1>How the platform works</h1>
          <p className="lede">A preview goes from pull request to running site without anyone touching the cluster by hand.</p>
        </div>
      </header>
      <ol className="flow">
        {steps.map((s) => (
          <li key={s.title}>
            <strong>{s.title}</strong> {s.body}
          </li>
        ))}
      </ol>
      <h2 className="section-title">Tools</h2>
      <div className="tools">
        {tools.map((t) => (
          <a key={t.name} className="tool" href={t.url} target="_blank" rel="noreferrer">
            <strong>{t.name}</strong>
            <span>{t.what}</span>
            <code>{t.url.replace(/^https?:\/\//, "")}</code>
          </a>
        ))}
      </div>
      <p className="muted small">
        Running in {config.mode} mode, version {config.version}. Previews live at <code>*.{config.settings.baseDomain}</code>.
      </p>
    </section>
  );
}
