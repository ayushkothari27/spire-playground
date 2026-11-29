import type { Agent } from "../api/client";
import { formatRelative, formatSelector, shortenId } from "../lib/format";

interface Props {
  agents: Agent[] | undefined;
  now: Date;
}

/** Lists attested agents: one per node in a real deployment. */
export function AgentsPanel({ agents, now }: Props) {
  return (
    <section className="panel" aria-labelledby="agents-title">
      <header className="panel__header">
        <h2 id="agents-title">Agents</h2>
        <span className="count">{agents?.length ?? "–"}</span>
      </header>

      {agents === undefined && <p className="muted">Loading…</p>}
      {agents?.length === 0 && <p className="muted">No agents have attested yet.</p>}

      <ul className="list">
        {agents?.map((a) => (
          <li key={a.id} className="card">
            <div className="card__title" title={a.id}>
              <span className={`dot ${a.banned ? "dot--red" : "dot--green"}`} />
              <code>{shortenId(a.id)}</code>
            </div>
            <dl className="facts">
              <dt>Attestation</dt>
              <dd>{a.attestationType}</dd>
              <dt>Cert expires</dt>
              <dd>{formatRelative(a.expiresAt, now)}</dd>
              <dt>Can re-attest</dt>
              <dd>{a.canReattest ? "yes" : "no"}</dd>
              {a.selectors.length > 0 && (
                <>
                  <dt>Selectors</dt>
                  <dd>{a.selectors.map(formatSelector).join(", ")}</dd>
                </>
              )}
            </dl>
          </li>
        ))}
      </ul>
    </section>
  );
}
