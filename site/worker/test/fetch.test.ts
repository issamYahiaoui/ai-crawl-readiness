import { describe, expect, it } from "vitest";
import { guardedFetch, toBase64, type FetchDeps } from "../fetch.ts";
import { checkURL, dohResolver, RefusedError } from "../guard.ts";

const limits = { timeoutMs: 2000, maxBytes: 16, maxRedirects: 2, userAgent: "test" };

/** A fake internet: DNS answers per host and responses per URL. */
function net(dns: Record<string, string[]>, pages: Record<string, () => Response>) {
  const requested: string[] = [];
  const deps: FetchDeps = {
    resolve: async (host) => dns[host] ?? [],
    fetch: async (input) => {
      const url = String(input);
      requested.push(url);
      const page = pages[url];
      return page ? page() : new Response("missing", { status: 404 });
    },
  };
  return { deps, requested };
}

const redirect = (to: string) => () => new Response(null, { status: 302, headers: { location: to } });
const decode = (b64: string) => atob(b64);

describe("checkURL", () => {
  it.each([
    ["ftp://example.com/", "only http and https"],
    ["file:///etc/passwd", "only http and https"],
    ["https://user:pw@example.com/", "credentials"],
    ["https://example.com:8443/", "default ports"],
    ["http://localhost/", "internal host name"],
    ["http://intranet/", "internal host name"],
    ["http://metadata.google.internal/", "internal host name"],
    ["http://printer.local/", "internal host name"],
    ["http://127.0.0.1/", "private or internal"],
    ["http://2130706433/", "private or internal"],
    ["http://0x7f.1/", "private or internal"],
    ["http://[::1]/", "private or internal"],
    ["http://[::ffff:169.254.169.254]/", "private or internal"],
    ["http://169.254.169.254/latest/meta-data/", "private or internal"],
    ["not a url", "not a valid URL"],
  ])("refuses %s", (url, message) => {
    expect(() => checkURL(url)).toThrow(RefusedError);
    expect(() => checkURL(url)).toThrow(message);
  });
  it("accepts a public URL", () => expect(checkURL("https://example.com/a?b=1").hostname).toBe("example.com"));
});

describe("guardedFetch", () => {
  it("returns status, headers and the body as base64", async () => {
    const { deps } = net(
      { "example.com": ["93.184.215.14"] },
      {
        "https://example.com/": () =>
          new Response("<h1>Hi</h1>", {
            headers: { "content-type": "text/html", "x-robots-tag": "noai", link: '</>; rel="canonical"' },
          }),
      },
    );
    const got = await guardedFetch("https://example.com/", deps, limits);
    expect(got.status).toBe(200);
    expect(got.contentType).toBe("text/html");
    expect(got.headers["x-robots-tag"]).toBe("noai");
    expect(got.headers.link).toBe('</>; rel="canonical"');
    expect(decode(got.body)).toBe("<h1>Hi</h1>");
    expect(got.truncated).toBe(false);
  });

  it("refuses a host whose DNS answer is private", async () => {
    const { deps, requested } = net({ "evil.example": ["93.184.215.14", "10.0.0.1"] }, {});
    await expect(guardedFetch("https://evil.example/", deps, limits)).rejects.toThrow("10.0.0.1");
    expect(requested).toEqual([]);
  });

  it("refuses a host whose AAAA answer is loopback", async () => {
    const { deps } = net({ "six.example": ["::1"] }, {});
    await expect(guardedFetch("https://six.example/", deps, limits)).rejects.toThrow("private or internal");
  });

  it("refuses a host that does not resolve", async () => {
    const { deps } = net({}, {});
    await expect(guardedFetch("https://nowhere.example/", deps, limits)).rejects.toThrow("does not resolve");
  });

  it("checks every redirect target against the address rules", async () => {
    const { deps, requested } = net(
      { "example.com": ["93.184.215.14"] },
      { "https://example.com/": redirect("http://169.254.169.254/latest/meta-data/") },
    );
    await expect(guardedFetch("https://example.com/", deps, limits)).rejects.toThrow("private or internal");
    expect(requested).toEqual(["https://example.com/"]);
  });

  it("checks the DNS answer of every redirect target", async () => {
    const { deps, requested } = net(
      { "example.com": ["93.184.215.14"], "rebind.example": ["192.168.1.1"] },
      { "https://example.com/": redirect("https://rebind.example/") },
    );
    await expect(guardedFetch("https://example.com/", deps, limits)).rejects.toThrow("192.168.1.1");
    expect(requested).toEqual(["https://example.com/"]);
  });

  it("follows relative redirects and reports the final URL", async () => {
    const { deps } = net(
      { "example.com": ["93.184.215.14"] },
      { "https://example.com/": redirect("/home"), "https://example.com/home": () => new Response("home") },
    );
    const got = await guardedFetch("https://example.com/", deps, limits);
    expect(got.url).toBe("https://example.com/home");
    expect(decode(got.body)).toBe("home");
  });

  it("stops after the redirect limit", async () => {
    const { deps } = net(
      { "example.com": ["93.184.215.14"] },
      {
        "https://example.com/a": redirect("/b"),
        "https://example.com/b": redirect("/c"),
        "https://example.com/c": redirect("/d"),
      },
    );
    await expect(guardedFetch("https://example.com/a", deps, limits)).rejects.toThrow("more than 2 redirects");
  });

  it("cuts the body at the byte limit", async () => {
    const { deps } = net(
      { "example.com": ["93.184.215.14"] },
      { "https://example.com/": () => new Response("x".repeat(100)) },
    );
    const got = await guardedFetch("https://example.com/", deps, limits);
    expect(decode(got.body)).toBe("x".repeat(16));
    expect(got.truncated).toBe(true);
  });

  it("gives up at the deadline", async () => {
    const deps: FetchDeps = {
      resolve: async () => ["93.184.215.14"],
      fetch: (_input, init) =>
        new Promise((_resolve, reject) => init?.signal?.addEventListener("abort", () => reject(new Error("aborted")))),
    };
    await expect(guardedFetch("https://example.com/", deps, { ...limits, timeoutMs: 50 })).rejects.toThrow(
      "no answer within",
    );
  });
});

describe("dohResolver", () => {
  it("collects A and AAAA answers and skips CNAMEs", async () => {
    const fake = (async (input: RequestInfo | URL) => {
      const type = new URL(String(input)).searchParams.get("type");
      const answers =
        type === "A"
          ? [
              { type: 5, data: "alias.example." },
              { type: 1, data: "93.184.215.14" },
            ]
          : [{ type: 28, data: "2606:2800::1" }];
      return Response.json({ Status: 0, Answer: answers });
    }) as typeof fetch;
    expect(await dohResolver("https://dns.example/dns-query", fake, 1000)("example.com")).toEqual([
      "93.184.215.14",
      "2606:2800::1",
    ]);
  });
});

describe("toBase64", () => {
  it("round-trips bytes larger than one chunk", () => {
    const bytes = new Uint8Array(70_000).map((_, i) => i % 256);
    const back = Uint8Array.from(atob(toBase64(bytes)), (c) => c.charCodeAt(0));
    expect(back).toEqual(bytes);
  });
});
