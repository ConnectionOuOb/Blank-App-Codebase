export type Point = {
  x: number;
  y: number;
  z: number;
  value: number;
};

export type Scene = {
  resolution: number;
  frequency: number;
  phase: number;
  point_count: number;
  value_min: number;
  value_max: number;
  points: Point[];
};

export type ApiError = {
  code: string;
  message: string;
  requestId?: string;
};

const apiBase = process.env.NEXT_PUBLIC_API_BASE ?? "http://127.0.0.1:8080";

async function parseError(res: Response): Promise<ApiError> {
  try {
    const body = (await res.json()) as { error?: ApiError };
    if (body.error?.code) {
      return body.error;
    }
  } catch {
    // Fall through to a generic error when the body is not JSON.
  }
  return { code: "HTTP_ERROR", message: `HTTP ${res.status}` };
}

function authHeaders(token: string): HeadersInit {
  return {
    Authorization: `Bearer ${token}`,
  };
}

export async function fetchReady(): Promise<boolean> {
  const res = await fetch(`${apiBase}/readyz`, { cache: "no-store" });
  return res.ok;
}

export async function fetchScene(token: string): Promise<Scene | null> {
  const res = await fetch(`${apiBase}/v1/scene`, {
    cache: "no-store",
    headers: authHeaders(token),
  });
  if (res.status === 404) {
    return null;
  }
  if (!res.ok) {
    throw await parseError(res);
  }
  return (await res.json()) as Scene;
}

export async function computeScene(
  token: string,
  input: { resolution: number; frequency: number; phase: number },
): Promise<Scene> {
  const res = await fetch(`${apiBase}/v1/compute`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...authHeaders(token),
    },
    body: JSON.stringify(input),
  });
  if (!res.ok) {
    throw await parseError(res);
  }
  return (await res.json()) as Scene;
}
