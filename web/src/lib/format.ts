// Small display helpers, kept pure so they're easy to test.

import type { Selector } from "../api/client";

/** "unix:uid:1002" — the same format the SPIRE CLI uses. */
export function formatSelector(s: Selector): string {
  return `${s.type}:${s.value}`;
}

/** Turns 0 into "default" and seconds into "45s", "1m", "1h 30m". */
export function formatTtl(seconds: number): string {
  if (seconds <= 0) return "default";
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  const parts = [h && `${h}h`, m && `${m}m`, s && `${s}s`].filter(Boolean);
  return parts.join(" ");
}

/** "in 4m 10s" / "expired 12s ago", relative to `now`. */
export function formatRelative(iso: string | undefined, now: Date): string {
  if (!iso) return "unknown";
  const diff = Math.round((new Date(iso).getTime() - now.getTime()) / 1000);
  if (diff === 0) return "now";
  const text = formatTtl(Math.abs(diff));
  return diff > 0 ? `in ${text}` : `expired ${text} ago`;
}

/**
 * Shortens IDs that end in a long random segment, like an agent's join token:
 * ".../join_token/1dc7f655-30d4-41b1-..." → ".../join_token/1dc7f655…".
 * Short or human-readable IDs ("spiffe://example.org/client", "unix:uid:1002") are left alone.
 */
export function shortenId(id: string, keep = 8, minTail = 20): string {
  const last = id.lastIndexOf("/");
  if (last === -1) return id;
  const tail = id.slice(last + 1);
  if (tail.length < minTail) return id;
  return `${id.slice(0, last + 1)}${tail.slice(0, keep)}…`;
}
