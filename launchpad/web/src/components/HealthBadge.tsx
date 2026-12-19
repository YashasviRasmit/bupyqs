import type { Health } from "../api";

const words: Record<string, string> = {
  Healthy: "Healthy",
  Progressing: "Deploying",
  Missing: "Deploying",
  Degraded: "Failing",
  Suspended: "Paused",
  Unknown: "Unknown",
  Deleting: "Deleting",
};

export function healthTone(h: Health | string): "ok" | "busy" | "bad" | "idle" {
  if (h === "Healthy") return "ok";
  if (h === "Progressing" || h === "Missing" || h === "Deleting") return "busy";
  if (h === "Degraded") return "bad";
  return "idle";
}

export function HealthBadge({ health }: { health: Health }) {
  const tone = healthTone(health);
  return (
    <span className={`badge badge-${tone}`} title={`Argo CD reports ${health}`}>
      <span className="badge-dot" aria-hidden="true" />
      {words[health] ?? health}
    </span>
  );
}
