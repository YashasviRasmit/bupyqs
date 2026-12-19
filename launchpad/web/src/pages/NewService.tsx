import { useEffect, useState, type FormEvent } from "react";
import { api, type Template } from "../api";

const NAME_RE = /^[a-z]([a-z0-9-]{0,18}[a-z0-9])?$/;

export function NewService({ notify }: { notify: (msg: string) => void }) {
  const [templates, setTemplates] = useState<Template[]>([]);
  const [template, setTemplate] = useState("go-service");
  const [name, setName] = useState("");
  const [repoOwner, setRepoOwner] = useState("");
  const [owner, setOwner] = useState("");
  const [description, setDescription] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    api.templates().then(setTemplates, (e: Error) => setError(e.message));
  }, []);

  const nameProblem = name && !NAME_RE.test(name) ? "Use lowercase letters, digits and dashes, starting with a letter, up to 20 characters." : undefined;

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (nameProblem) return;
    setBusy(true);
    setError(undefined);
    try {
      const blob = await api.scaffold({ name, template, repoOwner, owner, description });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${name}.zip`;
      a.click();
      URL.revokeObjectURL(url);
      notify(`Downloaded ${name}.zip. Unzip it and push it to a new GitHub repository.`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section>
      <header className="page-head">
        <div>
          <h1>New service</h1>
          <p className="lede">
            Start a service on the golden path: a Dockerfile, CI that tests, scans and publishes the image, health checks and a
            catalog entry, all ready before you write any code.
          </p>
        </div>
      </header>

      <form className="form form-wide" onSubmit={submit}>
        <fieldset className="field">
          <legend className="field-label">Template</legend>
          <div className="choices choices-grid">
            {templates.map((t) => (
              <label key={t.id} className={`choice ${template === t.id ? "is-on" : ""}`}>
                <input type="radio" name="template" checked={template === t.id} onChange={() => setTemplate(t.id)} />
                <span>
                  <strong>{t.title}</strong>
                  <small>{t.description}</small>
                </span>
              </label>
            ))}
          </div>
        </fieldset>

        <div className="field-row">
          <label className="field">
            <span className="field-label">Service name</span>
            <input
              value={name}
              onChange={(e) => setName(e.target.value.trim())}
              placeholder="notes-api"
              required
              maxLength={20}
              aria-invalid={!!nameProblem}
              aria-describedby="name-help"
            />
            <span id="name-help" className={nameProblem ? "field-error" : "field-help"}>
              {nameProblem ?? "Becomes the repository, image and Kubernetes names."}
            </span>
          </label>
          <label className="field">
            <span className="field-label">GitHub owner</span>
            <input value={repoOwner} onChange={(e) => setRepoOwner(e.target.value.trim())} placeholder="YashasviRasmit" required maxLength={39} />
            <span className="field-help">The user or organisation that will own the repository.</span>
          </label>
        </div>
        <div className="field-row">
          <label className="field">
            <span className="field-label">Owning team or person</span>
            <input value={owner} onChange={(e) => setOwner(e.target.value)} placeholder="Same as the GitHub owner" maxLength={64} />
          </label>
          <label className="field">
            <span className="field-label">What it does</span>
            <input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="One sentence for the catalog" maxLength={200} />
          </label>
        </div>

        {error && (
          <p className="form-error" role="alert">
            {error}
          </p>
        )}
        <div className="form-actions form-actions-left">
          <button type="submit" className="button button-primary" disabled={busy || !name || !repoOwner}>
            {busy ? "Generating…" : "Download starter repository"}
          </button>
        </div>
      </form>
    </section>
  );
}
