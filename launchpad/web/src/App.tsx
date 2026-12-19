import { useCallback, useEffect, useState } from "react";
import { api, type Config, type Service } from "./api";
import { Catalog } from "./pages/Catalog";
import { NewService } from "./pages/NewService";
import { Platform } from "./pages/Platform";
import { Previews } from "./pages/Previews";
import { hrefFor, useRoute, type Route } from "./router";

const nav: { route: Route; label: string }[] = [
  { route: "previews", label: "Previews" },
  { route: "catalog", label: "Catalog" },
  { route: "new-service", label: "New service" },
  { route: "platform", label: "Platform" },
];

export function App() {
  const [route, go] = useRoute();
  const [config, setConfig] = useState<Config | undefined>();
  const [services, setServices] = useState<Service[]>([]);
  const [fatal, setFatal] = useState<string | undefined>();
  const [toast, setToast] = useState<string | undefined>();

  useEffect(() => {
    Promise.all([api.config(), api.services()]).then(
      ([c, s]) => {
        setConfig(c);
        setServices(s);
      },
      (e: Error) => setFatal(e.message),
    );
  }, []);

  useEffect(() => {
    if (!toast) return;
    const id = window.setTimeout(() => setToast(undefined), 6000);
    return () => window.clearTimeout(id);
  }, [toast]);

  const notify = useCallback((m: string) => setToast(m), []);

  return (
    <div className="shell">
      <a className="skip" href="#main">
        Skip to content
      </a>
      <aside className="side">
        <a className="brand" href="/" onClick={(e) => { e.preventDefault(); go("previews"); }}>
          <svg viewBox="0 0 32 32" aria-hidden="true" className="brand-mark">
            <rect width="32" height="32" rx="7" />
            <path d="M9 22h14M12 18h8M14.5 14h3" />
          </svg>
          <span>Launchpad</span>
        </a>
        <nav aria-label="Main">
          <ul>
            {nav.map((n) => (
              <li key={n.route}>
                <a
                  href={hrefFor(n.route)}
                  aria-current={route === n.route ? "page" : undefined}
                  onClick={(e) => {
                    if (e.metaKey || e.ctrlKey || e.shiftKey) return;
                    e.preventDefault();
                    go(n.route);
                  }}
                >
                  {n.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
        {config?.mode === "demo" && (
          <p className="side-note">Demo mode: sample data, nothing is deployed.</p>
        )}
      </aside>

      <main id="main" className="main">
        {fatal && (
          <div className="callout callout-bad" role="alert">
            <strong>The portal cannot reach the Launchpad API.</strong> {fatal}
          </div>
        )}
        {!config && !fatal && <p className="muted">Loading…</p>}
        {config && route === "previews" && <Previews config={config} services={services} notify={notify} />}
        {config && route === "catalog" && <Catalog services={services} />}
        {config && route === "new-service" && <NewService notify={notify} />}
        {config && route === "platform" && <Platform config={config} />}
      </main>

      <div className="toast-region" role="status" aria-live="polite">
        {toast && <div className="toast">{toast}</div>}
      </div>
    </div>
  );
}
