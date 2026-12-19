import type { Preview } from "../api";
import { timeLeft } from "../time";

/** The countdown bar: how much of a manual preview's lifetime is left. */
export function Lifetime({ preview, now }: { preview: Preview; now: number }) {
  if (preview.kind === "pr" || !preview.expiresAt) {
    return (
      <div className="lifetime lifetime-pr">
        <span>Until PR #{preview.pr} closes</span>
      </div>
    );
  }
  const t = timeLeft(preview.createdAt, preview.expiresAt, now);
  return (
    <div className={`lifetime lifetime-${t.urgency}`}>
      <div
        className="lifetime-track"
        role="meter"
        aria-label="Time left"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(t.fraction * 100)}
        aria-valuetext={t.label}
      >
        <div className="lifetime-fill" style={{ width: `${t.fraction * 100}%` }} />
      </div>
      <span>{t.label}</span>
    </div>
  );
}
