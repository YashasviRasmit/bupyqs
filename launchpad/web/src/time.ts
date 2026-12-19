// Small time helpers, kept pure so they are easy to test.

/** "2h 5m", "45m", "under a minute". */
export function formatDuration(ms: number): string {
  if (ms < 60_000) return "under a minute";
  const totalMinutes = Math.floor(ms / 60_000);
  const days = Math.floor(totalMinutes / 1440);
  const hours = Math.floor((totalMinutes % 1440) / 60);
  const minutes = totalMinutes % 60;
  if (days > 0) return hours > 0 ? `${days}d ${hours}h` : `${days}d`;
  if (hours > 0) return minutes > 0 ? `${hours}h ${minutes}m` : `${hours}h`;
  return `${minutes}m`;
}

/** "3h ago", "just now". */
export function timeAgo(iso: string, now: number): string {
  const ms = now - Date.parse(iso);
  if (ms < 60_000) return "just now";
  return `${formatDuration(ms)} ago`;
}

export interface TimeLeft {
  /** Share of the lifetime still left, from 0 to 1. */
  fraction: number;
  label: string;
  urgency: "plenty" | "soon" | "expired";
}

/** How much of a preview's lifetime is left, for the countdown bar. */
export function timeLeft(createdAt: string, expiresAt: string, now: number): TimeLeft {
  const start = Date.parse(createdAt);
  const end = Date.parse(expiresAt);
  const left = end - now;
  if (left <= 0) return { fraction: 0, label: "Expired, removal pending", urgency: "expired" };
  const total = Math.max(end - start, 1);
  const fraction = Math.min(1, Math.max(0, left / total));
  return { fraction, label: `${formatDuration(left)} left`, urgency: left < 60 * 60_000 ? "soon" : "plenty" };
}

/** Short commit: the first 7 characters of a SHA, or the ref as given. */
export function shortRevision(rev: string): string {
  return /^[0-9a-f]{40}$/.test(rev) ? rev.slice(0, 7) : rev;
}
