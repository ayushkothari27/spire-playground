import { useEffect, useRef, useState } from "react";

export interface PollState<T> {
  data: T | undefined; // last successful result, kept while errors happen
  error: string | undefined; // message from the most recent failure, cleared on success
  updatedAt: Date | undefined; // time of the last successful fetch
}

/**
 * Calls `fetcher` immediately and then every `intervalMs`.
 *
 * - Waits for each call to finish before scheduling the next, so slow
 *   responses never pile up.
 * - Keeps the last good data on screen when a call fails.
 * - Cancels the in-flight request when the component unmounts.
 */
export function usePolling<T>(
  fetcher: (signal: AbortSignal) => Promise<T>,
  intervalMs: number,
): PollState<T> {
  const [state, setState] = useState<PollState<T>>({
    data: undefined,
    error: undefined,
    updatedAt: undefined,
  });

  // Keep the latest fetcher without restarting the loop on every render.
  const fetcherRef = useRef(fetcher);
  fetcherRef.current = fetcher;

  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout>;

    const tick = async () => {
      try {
        const data = await fetcherRef.current(controller.signal);
        setState({ data, error: undefined, updatedAt: new Date() });
      } catch (err) {
        if (controller.signal.aborted) return;
        const message = err instanceof Error ? err.message : String(err);
        setState((prev) => ({ ...prev, error: message }));
      }
      if (!controller.signal.aborted) timer = setTimeout(tick, intervalMs);
    };

    tick();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [intervalMs]);

  return state;
}
