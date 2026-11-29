// Typed client for the Control Room backend. Types mirror internal/spire/types.go.

export interface Selector {
  type: string;
  value: string;
}

export interface Agent {
  id: string;
  attestationType: string;
  expiresAt?: string; // RFC 3339; missing when unknown
  selectors: Selector[];
  banned: boolean;
  canReattest: boolean;
}

export interface Entry {
  id: string;
  spiffeId: string;
  parentId: string;
  selectors: Selector[];
  x509TtlSeconds: number; // 0 = server default
  jwtTtlSeconds: number; // 0 = server default
  createdAt?: string;
}

/** Error from the backend, carrying its human-readable message. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

/** GET a JSON endpoint, turning network and HTTP failures into ApiError. */
async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, { signal, headers: { Accept: "application/json" } });
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") throw err;
    throw new ApiError("Control Room server is unreachable", 0);
  }

  if (!res.ok) {
    // The backend sends {"error": "..."}; fall back to the status text otherwise.
    const body = await res.json().catch(() => ({}));
    throw new ApiError(body.error ?? `${res.status} ${res.statusText}`, res.status);
  }
  return res.json() as Promise<T>;
}

export async function listAgents(signal?: AbortSignal): Promise<Agent[]> {
  return (await getJSON<{ agents: Agent[] }>("/api/agents", signal)).agents;
}

export async function listEntries(signal?: AbortSignal): Promise<Entry[]> {
  return (await getJSON<{ entries: Entry[] }>("/api/entries", signal)).entries;
}
