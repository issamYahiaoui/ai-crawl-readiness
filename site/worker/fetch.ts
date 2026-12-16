// guardedFetch requests one URL for the playground: every hop of a redirect
// chain passes the URL checks and the DNS check, the whole chain shares one
// deadline, and the body is cut at a byte limit.
import { checkAddresses, checkURL, RefusedError, type Resolver } from "./guard.ts";

export interface FetchLimits {
  timeoutMs: number;
  maxBytes: number;
  maxRedirects: number;
  userAgent: string;
}

export interface FetchDeps {
  fetch: typeof fetch;
  resolve: Resolver;
}

/** Fetched is the endpoint's answer for a URL it reached. The body is base64. */
export interface Fetched {
  url: string;
  status: number;
  contentType: string;
  headers: Record<string, string>;
  body: string;
  truncated: boolean;
}

const redirectStatuses = new Set([301, 302, 303, 307, 308]);

/** guardedFetch follows redirects itself so that every hop is checked. */
export async function guardedFetch(raw: string, deps: FetchDeps, limits: FetchLimits): Promise<Fetched> {
  const signal = AbortSignal.timeout(limits.timeoutMs);
  let url = checkURL(raw);
  for (let hop = 0; ; hop++) {
    await checkAddresses(url, deps.resolve);
    let res: Response;
    try {
      res = await deps.fetch(url.toString(), {
        method: "GET",
        redirect: "manual",
        signal,
        headers: {
          "user-agent": limits.userAgent,
          accept: "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,*/*;q=0.5",
        },
      });
    } catch (err) {
      if (signal.aborted) throw new RefusedError(`no answer within ${limits.timeoutMs / 1000} seconds`);
      throw new RefusedError(`could not reach ${url.hostname}: ${err instanceof Error ? err.message : String(err)}`);
    }
    const location = res.headers.get("location");
    if (redirectStatuses.has(res.status) && location) {
      await res.body?.cancel();
      if (hop >= limits.maxRedirects) throw new RefusedError(`more than ${limits.maxRedirects} redirects`);
      url = checkURL(location, url);
      continue;
    }
    const { bytes, truncated } = await readCapped(res, limits.maxBytes, signal);
    return {
      url: url.toString(),
      status: res.status,
      contentType: res.headers.get("content-type") ?? "",
      headers: {
        "x-robots-tag": res.headers.get("x-robots-tag") ?? "",
        "last-modified": res.headers.get("last-modified") ?? "",
        link: res.headers.get("link") ?? "",
      },
      body: toBase64(bytes),
      truncated,
    };
  }
}

async function readCapped(
  res: Response,
  max: number,
  signal: AbortSignal,
): Promise<{ bytes: Uint8Array; truncated: boolean }> {
  if (!res.body) return { bytes: new Uint8Array(), truncated: false };
  const reader = res.body.getReader();
  const chunks: Uint8Array[] = [];
  let size = 0;
  let truncated = false;
  try {
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (size + value.byteLength > max) {
        chunks.push(value.subarray(0, max - size));
        size = max;
        truncated = true;
        await reader.cancel();
        break;
      }
      chunks.push(value);
      size += value.byteLength;
    }
  } catch {
    if (signal.aborted) truncated = true;
    else throw new RefusedError("the response body could not be read");
  }
  const out = new Uint8Array(size);
  let at = 0;
  for (const c of chunks) {
    out.set(c, at);
    at += c.byteLength;
  }
  return { bytes: out, truncated };
}

/** toBase64 encodes bytes without building one huge argument list. */
export function toBase64(bytes: Uint8Array): string {
  let bin = "";
  for (let i = 0; i < bytes.length; i += 0x8000) {
    bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  }
  return btoa(bin);
}
