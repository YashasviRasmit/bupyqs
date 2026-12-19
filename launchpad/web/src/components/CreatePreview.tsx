import { useEffect, useState, type FormEvent } from "react";
import { api, type Config, type Preview, type PullRequest, type Service } from "../api";
import { timeAgo } from "../time";

interface Props {
  services: Service[];
  config: Config;
  onCreated: (p: Preview) => void;
  onCancel: () => void;
}

const OWNER_KEY = "launchpad.owner";

export function CreatePreview({ services, config, onCreated, onCancel }: Props) {
  const previewable = services.filter((s) => s.previewable);
  const [service, setService] = useState(previewable[0]?.name ?? "");
  const [source, setSource] = useState<"main" | "pr">("main");
  const [pr, setPr] = useState<number | undefined>();
  const [ttl, setTtl] = useState(config.settings.defaultTtlHours);
  const [owner, setOwner] = useState(() => localStorage.getItem(OWNER_KEY) ?? "");
  const [pulls, setPulls] = useState<PullRequest[] | undefined>();
  const [pullsNote, setPullsNote] = useState<string | undefined>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!service) return;
    let cancelled = false;
    setPulls(undefined);
    setPullsNote(undefined);
    api
      .pulls(service)
      .then((r) => {
        if (cancelled) return;
        setPulls(r.items);
        if (!r.available) setPullsNote("GitHub is not connected, so only main can be previewed.");
        else if (r.items.length === 0) setPullsNote("This repository has no open pull requests.");
      })
      .catch((e: Error) => !cancelled && setPullsNote(`Could not load pull requests: ${e.message}`));
    return () => {
      cancelled = true;
    };
  }, [service]);

  const ttlChoices = [1, 2, 4, 8, 24, 72].filter((h) => h <= config.settings.maxTtlHours);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (source === "pr" && !pr) {
      setError("Pick a pull request to preview.");
      return;
    }
    setBusy(true);
    setError(undefined);
    try {
      if (owner) localStorage.setItem(OWNER_KEY, owner);
      const created = await api.createPreview({ service, source, pr: source === "pr" ? pr : undefined, ttlHours: ttl, owner });
      onCreated(created);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  if (previewable.length === 0) {
    return <p className="muted">No service in the catalog has an image and a chart yet, so nothing can be previewed.</p>;
  }

  return (
    <form className="form" onSubmit={submit}>
      <label className="field">
        <span className="field-label">Service</span>
        <select value={service} onChange={(e) => setService(e.target.value)}>
          {previewable.map((s) => (
            <option key={s.name} value={s.name}>
              {s.title}
            </option>
          ))}
        </select>
      </label>

      <fieldset className="field">
        <legend className="field-label">Build from</legend>
        <div className="choices">
          <label className={`choice ${source === "main" ? "is-on" : ""}`}>
            <input type="radio" name="source" checked={source === "main"} onChange={() => setSource("main")} />
            <span>
              <strong>main</strong>
              <small>What is live in production now</small>
            </span>
          </label>
          {(pulls ?? []).map((p) => (
            <label key={p.number} className={`choice ${source === "pr" && pr === p.number ? "is-on" : ""}`}>
              <input
                type="radio"
                name="source"
                checked={source === "pr" && pr === p.number}
                onChange={() => {
                  setSource("pr");
                  setPr(p.number);
                }}
              />
              <span>
                <strong>
                  #{p.number} {p.title}
                </strong>
                <small>
                  {p.author} updated {timeAgo(p.updatedAt, Date.now())}
                  {p.hasPreviewLabel ? ", already previewed automatically" : ""}
                </small>
              </span>
            </label>
          ))}
        </div>
        {pulls === undefined && !pullsNote && <p className="muted small">Loading open pull requests…</p>}
        {pullsNote && <p className="muted small">{pullsNote}</p>}
      </fieldset>

      <div className="field-row">
        <label className="field">
          <span className="field-label">Delete it after</span>
          <select value={ttl} onChange={(e) => setTtl(Number(e.target.value))}>
            {ttlChoices.map((h) => (
              <option key={h} value={h}>
                {h === 1 ? "1 hour" : h < 24 ? `${h} hours` : `${h / 24} day${h > 24 ? "s" : ""}`}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          <span className="field-label">Your name</span>
          <input value={owner} onChange={(e) => setOwner(e.target.value)} placeholder="anonymous" maxLength={64} autoComplete="nickname" />
        </label>
      </div>

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      <div className="form-actions">
        <button type="button" className="button button-quiet" onClick={onCancel}>
          Cancel
        </button>
        <button type="submit" className="button button-primary" disabled={busy}>
          {busy ? "Creating…" : "Create preview"}
        </button>
      </div>
    </form>
  );
}
