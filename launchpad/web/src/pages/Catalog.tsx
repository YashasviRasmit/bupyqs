import type { Service } from "../api";

export function Catalog({ services }: { services: Service[] }) {
  return (
    <section>
      <header className="page-head">
        <div>
          <h1>Service catalog</h1>
          <p className="lede">
            Every service the platform knows about. Each one is a <code>catalog-info.yaml</code> file in the Backstage format,
            so the catalog can move to Backstage later unchanged.
          </p>
        </div>
      </header>
      <div className="services">
        {services.map((s) => (
          <article key={s.name} className="service">
            <div className="service-head">
              <h2>{s.title}</h2>
              <span className={`lifecycle lifecycle-${s.lifecycle}`}>{s.lifecycle || "unknown"}</span>
            </div>
            <p>{s.description}</p>
            <dl className="facts">
              <div>
                <dt>Owner</dt>
                <dd>{s.owner || "nobody yet"}</dd>
              </div>
              <div>
                <dt>Type</dt>
                <dd>{s.type || "unknown"}</dd>
              </div>
              {s.repoSlug && (
                <div>
                  <dt>Repository</dt>
                  <dd>
                    <code>{s.repoSlug}</code>
                  </dd>
                </div>
              )}
              {s.image && (
                <div>
                  <dt>Image</dt>
                  <dd>
                    <code>{s.image}</code>
                  </dd>
                </div>
              )}
              <div>
                <dt>Previews</dt>
                <dd>{s.previewable ? "Yes, from main or any pull request" : "No image or chart, so no previews"}</dd>
              </div>
            </dl>
            {s.tags.length > 0 && (
              <ul className="tags" aria-label="Tags">
                {s.tags.map((t) => (
                  <li key={t}>{t}</li>
                ))}
              </ul>
            )}
            {s.links.length > 0 && (
              <p className="links">
                {s.links.map((l) => (
                  <a key={l.url} href={l.url} target="_blank" rel="noreferrer">
                    {l.title}
                  </a>
                ))}
              </p>
            )}
          </article>
        ))}
      </div>
    </section>
  );
}
