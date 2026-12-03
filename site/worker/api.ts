// POST /api/fetch lets the playground, which runs the audit in the browser as
// WebAssembly, read pages a browser cannot fetch across origins. Nothing a
// visitor sends is stored or logged.
import { z } from "zod";
import { guardedFetch, type FetchDeps, type FetchLimits } from "./fetch.ts";
import { RefusedError } from "./guard.ts";

export interface Env {
  ASSETS: Fetcher;
  FETCH_LIMITER: RateLimit;
}

export const limits: FetchLimits = {
  timeoutMs: 10_000,
  maxBytes: 2 * 1024 * 1024,
  maxRedirects: 5,
  userAgent: "OpenDoor-Playground (+https://github.com/issamYahiaoui/ai-crawl-readiness)",
};

/** The largest request body accepted, in bytes. */
export const maxRequestBytes = 4096;

const FetchRequest = z.strictObject({ url: z.string().trim().min(1).max(2048) });

export function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "content-type": "application/json; charset=utf-8",
      "cache-control": "no-store",
      "x-content-type-options": "nosniff",
    },
  });
}

async function readBody(request: Request): Promise<string | undefined> {
  const declared = Number(request.headers.get("content-length") ?? "0");
  if (declared > maxRequestBytes) return undefined;
  const text = await request.text();
  return new TextEncoder().encode(text).byteLength > maxRequestBytes ? undefined : text;
}

/** handleFetch serves POST /api/fetch. */
export async function handleFetch(request: Request, env: Env, deps: FetchDeps): Promise<Response> {
  if (request.method !== "POST") return json(405, { error: "use POST" });
  const site = request.headers.get("sec-fetch-site");
  if (site !== null && site !== "same-origin")
    return json(403, { error: "only the playground on this site can use this endpoint" });
  const client = request.headers.get("cf-connecting-ip") ?? "unknown";
  const { success } = await env.FETCH_LIMITER.limit({ key: client });
  if (!success) return json(429, { error: "too many requests: wait a minute and try again" });

  const text = await readBody(request);
  if (text === undefined) return json(413, { error: `the request is larger than ${maxRequestBytes} bytes` });
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch {
    return json(400, { error: 'send JSON: {"url": "https://…"}' });
  }
  const input = FetchRequest.safeParse(parsed);
  if (!input.success)
    return json(400, { error: 'send JSON: {"url": "https://…"}, with a URL of at most 2048 characters' });
  if (new URL(request.url).hostname === safeHost(input.data.url)) {
    return json(403, { error: "the playground cannot fetch its own site" });
  }
  try {
    return json(200, await guardedFetch(input.data.url, deps, limits));
  } catch (err) {
    if (err instanceof RefusedError) return json(422, { error: err.message });
    return json(502, { error: "the page could not be fetched" });
  }
}

function safeHost(raw: string): string {
  try {
    return new URL(raw).hostname;
  } catch {
    return "";
  }
}
