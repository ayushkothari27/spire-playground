import { describe, expect, it } from "vitest";
import { formatRelative, formatSelector, formatTtl, shortenId } from "./format";

describe("formatSelector", () => {
  it("joins type and value like the SPIRE CLI", () => {
    expect(formatSelector({ type: "unix", value: "uid:1002" })).toBe("unix:uid:1002");
  });
});

describe("formatTtl", () => {
  it.each([
    [0, "default"],
    [45, "45s"],
    [60, "1m"],
    [3600, "1h"],
    [5430, "1h 30m 30s"],
  ])("%i → %s", (input, want) => {
    expect(formatTtl(input)).toBe(want);
  });
});

describe("formatRelative", () => {
  const now = new Date("2026-01-01T00:00:00Z");

  it("describes future times", () => {
    expect(formatRelative("2026-01-01T00:01:30Z", now)).toBe("in 1m 30s");
  });

  it("describes past times as expired", () => {
    expect(formatRelative("2025-12-31T23:59:48Z", now)).toBe("expired 12s ago");
  });

  it("handles missing values", () => {
    expect(formatRelative(undefined, now)).toBe("unknown");
  });
});

describe("shortenId", () => {
  it("trims a long last segment", () => {
    expect(shortenId("spiffe://example.org/spire/agent/join_token/1dc7f655-30d4-41b1-9c1e")).toBe(
      "spiffe://example.org/spire/agent/join_token/1dc7f655…",
    );
  });

  it("leaves short IDs alone", () => {
    expect(shortenId("spiffe://example.org/client")).toBe("spiffe://example.org/client");
  });

  it("leaves values without a slash alone", () => {
    expect(shortenId("unix:uid:1002")).toBe("unix:uid:1002");
  });
});
