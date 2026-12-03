// The checks a URL must pass before the fetch endpoint requests it, applied to
// the visitor's URL and again to every redirect target.
import { isBlockedAddress, isIPLiteral } from "./address.ts";

/** A refused URL. Its message is shown to the visitor as is. */
export class RefusedError extends Error {
  override name = "RefusedError";
}

/** Resolver returns every A and AAAA address a name resolves to, CNAMEs followed. */
export type Resolver = (host: string) => Promise<string[]>;

const blockedSuffixes = [".localhost", ".local", ".internal", ".home.arpa", ".lan", ".intranet", ".corp"];

/** checkURL validates the shape of a URL: scheme, credentials, port and host name. */
export function checkURL(raw: string, base?: URL): URL {
  let u: URL;
  try {
    u = base ? new URL(raw, base) : new URL(raw);
  } catch {
    throw new RefusedError("not a valid URL");
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") {
    throw new RefusedError(`only http and https URLs can be fetched, not ${u.protocol.replace(":", "")}`);
  }
  if (u.username || u.password) throw new RefusedError("URLs with credentials are refused");
  if (u.port !== "") throw new RefusedError("only the default ports 80 and 443 can be fetched");
  const host = u.hostname.toLowerCase().replace(/\.$/, "");
  if (isIPLiteral(host)) {
    if (isBlockedAddress(host)) throw new RefusedError(`refusing to fetch a private or internal address: ${host}`);
    return u;
  }
  if (host === "localhost" || !host.includes(".") || blockedSuffixes.some((s) => host.endsWith(s))) {
    throw new RefusedError(`refusing to fetch an internal host name: ${host}`);
  }
  return u;
}

/** checkAddresses resolves the host of u and refuses it when any answer is not public. */
export async function checkAddresses(u: URL, resolve: Resolver): Promise<void> {
  const host = u.hostname.toLowerCase().replace(/\.$/, "");
  if (isIPLiteral(host)) return;
  const addresses = await resolve(host);
  if (addresses.length === 0) throw new RefusedError(`${host} does not resolve`);
  const bad = addresses.find((a) => isBlockedAddress(a));
  if (bad !== undefined)
    throw new RefusedError(`refusing to fetch ${host}: it resolves to the private or internal address ${bad}`);
}

interface DoHAnswer {
  Status?: number;
  Answer?: { type?: number; data?: string }[];
}

/** dohResolver resolves names over DNS over HTTPS (JSON API), A and AAAA in parallel. */
export function dohResolver(endpoint: string, fetcher: typeof fetch, timeoutMs: number): Resolver {
  const query = async (host: string, type: "A" | "AAAA"): Promise<string[]> => {
    const url = `${endpoint}?name=${encodeURIComponent(host)}&type=${type}`;
    const res = await fetcher(url, {
      headers: { accept: "application/dns-json" },
      signal: AbortSignal.timeout(timeoutMs),
    });
    if (!res.ok) throw new RefusedError(`could not resolve ${host}`);
    const body = (await res.json()) as DoHAnswer;
    const want = type === "A" ? 1 : 28;
    return (body.Answer ?? [])
      .filter((a) => a.type === want && typeof a.data === "string")
      .map((a) => a.data as string);
  };
  return async (host) => {
    const [a, aaaa] = await Promise.all([query(host, "A"), query(host, "AAAA")]);
    return [...a, ...aaaa];
  };
}
