// Types and calls for the Launchpad API (see launchpad/api/internal/httpapi).

export type Health = "Healthy" | "Progressing" | "Degraded" | "Missing" | "Suspended" | "Unknown" | "Deleting";

export interface Preview {
  name: string;
  service: string;
  kind: "pr" | "manual";
  ref: string;
  pr?: number;
  revision: string;
  imageTag: string;
  owner: string;
  namespace: string;
  url: string;
  createdAt: string;
  expiresAt?: string;
  health: Health;
  sync: string;
  message?: string;
}

export interface Summary {
  total: number;
  healthy: number;
  progressing: number;
  degraded: number;
  fromPullRequests: number;
  manual: number;
  expiringSoon: number;
  services: number;
  maxPreviews: number;
}

export interface Service {
  name: string;
  title: string;
  description: string;
  type: string;
  lifecycle: string;
  owner: string;
  system?: string;
  tags: string[];
  links: { url: string; title: string }[];
  repoSlug?: string;
  image?: string;
  chartPath?: string;
  previewable: boolean;
}

export interface PullRequest {
  number: number;
  title: string;
  author: string;
  branch: string;
  headSha: string;
  url: string;
  labels: string[];
  updatedAt: string;
  draft: boolean;
  hasPreviewLabel: boolean;
  previews: string[];
}

export interface Config {
  mode: string;
  version: string;
  github: boolean;
  links: { argocd: string; grafana: string; prometheus: string; repo: string };
  settings: { baseDomain: string; defaultTtlHours: number; maxTtlHours: number; maxPreviews: number; prPreviewsFromPortal: boolean };
}

export interface Template {
  id: string;
  title: string;
  description: string;
}

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    let message = `The server answered ${res.status}.`;
    try {
      const data = await res.json();
      if (data && typeof data.error === "string") message = data.error;
    } catch {
      // not JSON: keep the generic message
    }
    throw new ApiError(res.status, message);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const api = {
  config: () => request<Config>("GET", "/api/v1/config"),
  summary: () => request<Summary>("GET", "/api/v1/summary"),
  previews: () => request<{ items: Preview[] }>("GET", "/api/v1/previews").then((r) => r.items),
  services: () => request<{ items: Service[] }>("GET", "/api/v1/services").then((r) => r.items),
  pulls: (service: string) =>
    request<{ items: PullRequest[]; available: boolean }>("GET", `/api/v1/services/${encodeURIComponent(service)}/pulls`),
  createPreview: (body: { service: string; source: "main" | "pr"; pr?: number; ttlHours: number; owner: string }) =>
    request<Preview>("POST", "/api/v1/previews", body),
  extendPreview: (name: string, hours: number) =>
    request<Preview>("POST", `/api/v1/previews/${encodeURIComponent(name)}/extend`, { hours }),
  deletePreview: (name: string) => request<void>("DELETE", `/api/v1/previews/${encodeURIComponent(name)}`),
  templates: () => request<{ items: Template[] }>("GET", "/api/v1/templates").then((r) => r.items),
  scaffold: async (body: { name: string; template: string; repoOwner: string; owner: string; description: string }) => {
    const res = await fetch("/api/v1/scaffold", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw new ApiError(res.status, data.error ?? `The server answered ${res.status}.`);
    }
    return res.blob();
  },
};
