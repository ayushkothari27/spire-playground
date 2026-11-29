import type { Entry } from "../api/client";
import { formatSelector, formatTtl, shortenId } from "../lib/format";

interface Props {
  entries: Entry[] | undefined;
}

/** Lists registration entries: the rules that decide who gets which identity. */
export function EntriesPanel({ entries }: Props) {
  // Sort by SPIFFE ID so rows don't jump around between refreshes.
  const sorted = entries ? [...entries].sort((a, b) => a.spiffeId.localeCompare(b.spiffeId)) : undefined;

  return (
    <section className="panel panel--wide" aria-labelledby="entries-title">
      <header className="panel__header">
        <h2 id="entries-title">Registration entries</h2>
        <span className="count">{entries?.length ?? "–"}</span>
      </header>

      {sorted === undefined && <p className="muted">Loading…</p>}
      {sorted?.length === 0 && <p className="muted">No entries yet. Workloads can't get an identity.</p>}

      {sorted && sorted.length > 0 && (
        <div className="table-wrap">
          {/* On narrow screens CSS turns each row into a card, using data-label as the field name. */}
          <table className="entries">
            <thead>
              <tr>
                <th>SPIFFE ID</th>
                <th>Selectors (all must match)</th>
                <th>Parent</th>
                <th>X.509 TTL</th>
                <th>JWT TTL</th>
              </tr>
            </thead>
            <tbody>
              {sorted.map((e) => (
                <tr key={e.id}>
                  <td data-label="SPIFFE ID" className="nowrap">
                    <code>{e.spiffeId}</code>
                  </td>
                  <td data-label="Selectors">
                    {e.selectors.map((s) => (
                      <span key={formatSelector(s)} className="chip" title={formatSelector(s)}>
                        {shortenId(formatSelector(s))}
                      </span>
                    ))}
                  </td>
                  <td data-label="Parent">
                    <code className="muted" title={e.parentId}>
                      {shortenId(e.parentId)}
                    </code>
                  </td>
                  <td data-label="X.509 TTL">{formatTtl(e.x509TtlSeconds)}</td>
                  <td data-label="JWT TTL">{formatTtl(e.jwtTtlSeconds)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
