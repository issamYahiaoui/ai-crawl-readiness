// Which addresses the fetch endpoint refuses: anything that is not a public
// unicast address. Loopback, private, link-local (cloud metadata lives at
// 169.254.169.254), carrier-grade NAT, documentation, benchmarking, multicast
// and reserved ranges, and IPv6 ranges that can embed or translate to IPv4.

type V4Range = readonly [base: number, bits: number];

const blockedV4: readonly V4Range[] = [
  [v4("0.0.0.0"), 8],
  [v4("10.0.0.0"), 8],
  [v4("100.64.0.0"), 10],
  [v4("127.0.0.0"), 8],
  [v4("169.254.0.0"), 16],
  [v4("172.16.0.0"), 12],
  [v4("192.0.0.0"), 24],
  [v4("192.0.2.0"), 24],
  [v4("192.168.0.0"), 16],
  [v4("198.18.0.0"), 15],
  [v4("198.51.100.0"), 24],
  [v4("203.0.113.0"), 24],
  [v4("224.0.0.0"), 4],
  [v4("240.0.0.0"), 4],
];

// IPv6 prefixes refused inside global unicast (2000::/3), as [hextets, bits].
const blockedV6: readonly (readonly [readonly number[], number])[] = [
  [[0x2001, 0x0000], 32], // Teredo, embeds an IPv4 address
  [[0x2001, 0x0db8], 32], // documentation
  [[0x2002], 16], // 6to4, embeds an IPv4 address
];

function v4(s: string): number {
  const n = parseV4(s);
  if (n === undefined) throw new Error(`bad IPv4 literal ${s}`);
  return n;
}

/** parseV4 reads a dotted-quad IPv4 address into an unsigned 32-bit number. */
export function parseV4(s: string): number | undefined {
  const parts = s.split(".");
  if (parts.length !== 4) return undefined;
  let n = 0;
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p)) return undefined;
    const octet = Number(p);
    if (octet > 255) return undefined;
    n = n * 256 + octet;
  }
  return n;
}

/** parseV6 reads an IPv6 address, brackets allowed, into eight hextets. */
export function parseV6(input: string): number[] | undefined {
  let s = input.replace(/^\[|\]$/g, "").toLowerCase();
  const zone = s.indexOf("%");
  if (zone >= 0) s = s.slice(0, zone);
  if (!s.includes(":")) return undefined;
  const lastColon = s.lastIndexOf(":");
  const last = s.slice(lastColon + 1);
  if (last.includes(".")) {
    // A trailing dotted quad (::ffff:192.0.2.1) is two hextets.
    const n = parseV4(last);
    if (n === undefined) return undefined;
    s = `${s.slice(0, lastColon + 1)}${(n >>> 16).toString(16)}:${(n & 0xffff).toString(16)}`;
  }
  const halves = s.split("::");
  if (halves.length > 2) return undefined;
  const read = (h: string): number[] | undefined => {
    if (h === "") return [];
    const out: number[] = [];
    for (const g of h.split(":")) {
      if (!/^[0-9a-f]{1,4}$/.test(g)) return undefined;
      out.push(parseInt(g, 16));
    }
    return out;
  };
  const head = read(halves[0] ?? "");
  const rest = halves.length === 2 ? read(halves[1] ?? "") : [];
  if (!head || !rest) return undefined;
  const given = head.length + rest.length;
  if (halves.length === 1) {
    return given === 8 ? head : undefined;
  }
  if (given > 7) return undefined;
  return [...head, ...new Array<number>(8 - given).fill(0), ...rest];
}

function inV4(n: number, [base, bits]: V4Range): boolean {
  const mask = bits === 0 ? 0 : (0xffffffff << (32 - bits)) >>> 0;
  return (n & mask) >>> 0 === (base & mask) >>> 0;
}

function inV6(h: readonly number[], prefix: readonly number[], bits: number): boolean {
  for (let i = 0; i * 16 < bits; i++) {
    const take = Math.min(16, bits - i * 16);
    const mask = (0xffff << (16 - take)) & 0xffff;
    if (((h[i] ?? 0) & mask) !== ((prefix[i] ?? 0) & mask)) return false;
  }
  return true;
}

/** isBlockedAddress reports whether ip is anything but a public unicast address. Unparseable input is blocked. */
export function isBlockedAddress(ip: string): boolean {
  const n = parseV4(ip);
  if (n !== undefined) return blockedV4.some((r) => inV4(n, r));
  const h = parseV6(ip);
  if (!h) return true;
  // IPv4-mapped (::ffff:0:0/96): judge the embedded IPv4 address.
  if (h.slice(0, 5).every((x) => x === 0) && h[5] === 0xffff) {
    return isBlockedAddress(`${(h[6] ?? 0) >> 8}.${(h[6] ?? 0) & 255}.${(h[7] ?? 0) >> 8}.${(h[7] ?? 0) & 255}`);
  }
  // Only global unicast (2000::/3) is public; that excludes ::, ::1, fc00::/7,
  // fe80::/10, ff00::/8, 64:ff9b::/96 and the other special ranges below 2000::.
  if (!inV6(h, [0x2000], 3)) return true;
  return blockedV6.some(([p, bits]) => inV6(h, p, bits));
}

/** isIPLiteral reports whether a URL hostname is an IP address rather than a name. */
export function isIPLiteral(host: string): boolean {
  return parseV4(host) !== undefined || host.startsWith("[");
}
