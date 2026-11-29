import { useCallback, useEffect, useState } from "react";
import { listAgents, listEntries } from "./api/client";
import { AgentsPanel } from "./components/AgentsPanel";
import { EntriesPanel } from "./components/EntriesPanel";
import { StatusBanner } from "./components/StatusBanner";
import { usePolling } from "./hooks/usePolling";

const POLL_MS = 2000;

export function App() {
  // Fetch both lists together so the page always shows one consistent snapshot.
  const fetchAll = useCallback(async (signal: AbortSignal) => {
    const [agents, entries] = await Promise.all([listAgents(signal), listEntries(signal)]);
    return { agents, entries };
  }, []);
  const { data, error, updatedAt } = usePolling(fetchAll, POLL_MS);

  // Tick once a second so "expires in ..." counts down between polls.
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(id);
  }, []);

  return (
    <div className="app">
      <header className="topbar">
        <h1>SPIRE Control Room</h1>
        <span className="muted">trust domain: example.org</span>
      </header>

      <StatusBanner error={error} updatedAt={updatedAt} />

      <main className="grid">
        <AgentsPanel agents={data?.agents} now={now} />
        <EntriesPanel entries={data?.entries} />
      </main>
    </div>
  );
}
