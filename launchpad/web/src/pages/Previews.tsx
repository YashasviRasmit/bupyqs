import { useState } from "react";
import { api, type Config, type Preview, type Service, type Summary } from "../api";
import { CreatePreview } from "../components/CreatePreview";
import { Dialog } from "../components/Dialog";
import { HealthBadge, healthTone } from "../components/HealthBadge";
import { Lifetime } from "../components/Lifetime";
import { useNow, usePoll } from "../usePoll";
import { shortRevision, timeAgo } from "../time";

interface Props {
  config: Config;
  services: Service[];
  notify: (msg: string) => void;
}

export function Previews({ config, services, notify }: Props) {
  const previews = usePoll(api.previews, 5_000);
  const summary = usePoll(api.summary, 5_000);
  const now = useNow();
  const [creating, setCreating] = useState(false);
  const [pending, setPending] = useState<string | undefined>();

  const refresh = () => {
    void previews.refresh();
    void summary.refresh();
  };

  async function act(name: string, run: () => Promise<unknown>, done: string) {
    setPending(name);
    try {
      await run();
      notify(done);
      refresh();
    } catch (e) {
      notify(e instanceof Error ? e.message : String(e));
    } finally {
      setPending(undefined);
    }
  }

  const items = previews.data ?? [];
  return (
    <section>
      <header className="page-head">
        <div>
          <h1>Preview environments</h1>
          <p className="lede">
            Every pull request with the <code>preview</code> label gets its own copy of the site. Make one by hand to show
            someone main or any open pull request.
          </p>
        </div>
        <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
          Create preview
        </button>
      </header>

      {summary.data && <HealthStrip summary={summary.data} />}

      {previews.error && !previews.data && (
        <div className="callout callout-bad" role="alert">
          <strong>Launchpad cannot read previews right now.</strong> {previews.error} Check that Argo CD is running:{" "}
          <code>kubectl get pods -n argocd</code>
        </div>
      )}

      {previews.data && items.length === 0 && (
        <div className="empty">
          <h2>No previews running</h2>
          <p>Add the preview label to a pull request, or create one here from main.</p>
          <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
            Create preview
          </button>
        </div>
      )}

      {items.length > 0 && (
        <div className="board" role="table" aria-label="Preview environments">
          <div className="board-row board-head" role="row">
            <span role="columnheader">Preview</span>
            <span role="columnheader">Built from</span>
            <span role="columnheader">Status</span>
            <span role="columnheader">Lifetime</span>
            <span role="columnheader" className="sr-only">
              Actions
            </span>
          </div>
          {items.map((p) => (
            <PreviewRow
              key={p.name}
              p={p}
              now={now}
              busy={pending === p.name}
              onExtend={() => act(p.name, () => api.extendPreview(p.name, 2), `Added 2 hours to ${p.name}.`)}
              onDelete={() => {
                if (window.confirm(`Delete ${p.name}? Its namespace and everything in it will be removed.`)) {
                  void act(p.name, () => api.deletePreview(p.name), `Deleting ${p.name}.`);
                }
              }}
            />
          ))}
        </div>
      )}

      <Dialog title="Create a preview" open={creating} onClose={() => setCreating(false)}>
        <CreatePreview
          services={services}
          config={config}
          onCancel={() => setCreating(false)}
          onCreated={(p) => {
            setCreating(false);
            notify(`Creating ${p.name}. Argo CD is deploying it now.`);
            refresh();
          }}
        />
      </Dialog>
    </section>
  );
}

function HealthStrip({ summary }: { summary: Summary }) {
  const parts = [
    { tone: "ok", n: summary.healthy, word: "healthy" },
    { tone: "busy", n: summary.progressing, word: "deploying" },
    { tone: "bad", n: summary.degraded, word: "failing" },
  ];
  const total = Math.max(summary.total, 1);
  return (
    <div className="strip">
      <p className="strip-text">
        <strong>{summary.total}</strong> running: {summary.fromPullRequests} from pull requests and {summary.manual} of{" "}
        {summary.maxPreviews} made by hand.
        {summary.expiringSoon > 0 && ` ${summary.expiringSoon} will be deleted within the hour.`}
      </p>
      <div className="strip-bar" aria-hidden="true">
        {parts.map((p) => p.n > 0 && <span key={p.tone} className={`strip-seg tone-${p.tone}`} style={{ flexGrow: p.n / total }} />)}
      </div>
      <ul className="strip-legend">
        {parts.map((p) => (
          <li key={p.tone}>
            <span className={`dot tone-${p.tone}`} aria-hidden="true" />
            {p.n} {p.word}
          </li>
        ))}
      </ul>
    </div>
  );
}

interface RowProps {
  p: Preview;
  now: number;
  busy: boolean;
  onExtend: () => void;
  onDelete: () => void;
}

function PreviewRow({ p, now, busy, onExtend, onDelete }: RowProps) {
  const tone = healthTone(p.health);
  return (
    <div className={`board-row tone-edge-${tone}`} role="row" aria-busy={busy}>
      <div role="cell" className="cell-main">
        <a href={p.url} target="_blank" rel="noreferrer" className="preview-name">
          {p.name}
        </a>
        <span className="muted small">
          {p.service} in <code>{p.namespace}</code>, by {p.owner || "anonymous"}, {timeAgo(p.createdAt, now)}
        </span>
      </div>
      <div role="cell">
        <span className="ref">{p.kind === "pr" || p.pr ? `PR #${p.pr}` : "main"}</span>
        <span className="muted small">
          commit <code>{shortRevision(p.revision)}</code>, image <code>{p.imageTag}</code>
        </span>
      </div>
      <div role="cell" className="cell-status">
        <HealthBadge health={p.health} />
        {p.message && tone !== "ok" && <span className="status-note">{p.message}</span>}
      </div>
      <div role="cell">
        <Lifetime preview={p} now={now} />
      </div>
      <div role="cell" className="cell-actions">
        <a className="button button-small" href={p.url} target="_blank" rel="noreferrer">
          Open
        </a>
        {p.kind === "manual" && (
          <>
            <button type="button" className="button button-small button-quiet" onClick={onExtend} disabled={busy}>
              Add 2 hours
            </button>
            <button type="button" className="button button-small button-danger" onClick={onDelete} disabled={busy}>
              Delete
            </button>
          </>
        )}
      </div>
    </div>
  );
}
