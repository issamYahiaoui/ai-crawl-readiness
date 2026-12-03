// The site's Worker. Static assets are served by Cloudflare directly; only
// /api/* reaches this code. The entry module exports nothing but the handler.
import { handleFetch, json, type Env } from "./api.ts";
import type { FetchDeps } from "./fetch.ts";
import { dohResolver } from "./guard.ts";

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const path = new URL(request.url).pathname;
    if (path === "/api/fetch") {
      const deps: FetchDeps = {
        fetch: (input, init) => fetch(input, init),
        resolve: dohResolver("https://cloudflare-dns.com/dns-query", (input, init) => fetch(input, init), 3000),
      };
      return handleFetch(request, env, deps);
    }
    if (path.startsWith("/api/")) return json(404, { error: "not found" });
    return env.ASSETS.fetch(request);
  },
} satisfies ExportedHandler<Env>;
