import { describe, expect, it } from "vitest";
import worker from "../index.ts";
import { handleFetch, maxRequestBytes, type Env } from "../api.ts";
import type { FetchDeps } from "../fetch.ts";

function env(allowed = true): Env & { keys: string[] } {
  const keys: string[] = [];
  return {
    keys,
    ASSETS: { fetch: async () => new Response("asset") } as unknown as Fetcher,
    FETCH_LIMITER: {
      limit: async ({ key }: RateLimitOptions) => {
        keys.push(key);
        return { success: allowed };
      },
    },
  };
}

const deps: FetchDeps = {
  resolve: async () => ["93.184.215.14"],
  fetch: async () => new Response("<p>hello</p>", { headers: { "content-type": "text/html" } }),
};

function post(body: string, headers: Record<string, string> = {}): Request {
  return new Request("https://open-door.example.dev/api/fetch", {
    method: "POST",
    body,
    headers: { "content-type": "application/json", "cf-connecting-ip": "203.0.113.9", ...headers },
  });
}

describe("POST /api/fetch", () => {
  it("fetches a public page", async () => {
    const e = env();
    const res = await handleFetch(post(JSON.stringify({ url: "https://example.com/" })), e, deps);
    expect(res.status).toBe(200);
    expect(res.headers.get("cache-control")).toBe("no-store");
    const body = (await res.json()) as { status: number; body: string };
    expect(body.status).toBe(200);
    expect(atob(body.body)).toBe("<p>hello</p>");
    expect(e.keys).toEqual(["203.0.113.9"]);
  });

  it("rate limits per client", async () => {
    const res = await handleFetch(post(JSON.stringify({ url: "https://example.com/" })), env(false), deps);
    expect(res.status).toBe(429);
  });

  it.each([
    ["not JSON", "{", 400],
    ["no url", "{}", 400],
    ["unknown field", JSON.stringify({ url: "https://example.com/", cookie: "x" }), 400],
    ["url too long", JSON.stringify({ url: "https://example.com/" + "a".repeat(2100) }), 400],
    ["body too large", JSON.stringify({ url: "https://example.com/", pad: "a".repeat(maxRequestBytes) }), 413],
    ["private address", JSON.stringify({ url: "http://10.0.0.1/" }), 422],
    ["metadata address", JSON.stringify({ url: "http://169.254.169.254/" }), 422],
    ["its own site", JSON.stringify({ url: "https://open-door.example.dev/" }), 403],
  ])("rejects %s", async (_, body, status) => {
    const res = await handleFetch(post(body), env(), deps);
    expect(res.status).toBe(status);
    expect(((await res.json()) as { error: string }).error).toBeTruthy();
  });

  it("refuses cross-site callers", async () => {
    const res = await handleFetch(
      post(JSON.stringify({ url: "https://example.com/" }), { "sec-fetch-site": "cross-site" }),
      env(),
      deps,
    );
    expect(res.status).toBe(403);
  });

  it("refuses other methods", async () => {
    const res = await handleFetch(new Request("https://open-door.example.dev/api/fetch"), env(), deps);
    expect(res.status).toBe(405);
  });
});

describe("routing", () => {
  it("serves assets for every other path", async () => {
    const res = await worker.fetch(new Request("https://open-door.example.dev/playground"), env());
    expect(await res.text()).toBe("asset");
  });
  it("answers 404 for unknown API paths", async () => {
    const res = await worker.fetch(new Request("https://open-door.example.dev/api/other"), env());
    expect(res.status).toBe(404);
  });
});
