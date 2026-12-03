import { describe, expect, it } from "vitest";
import { isBlockedAddress, parseV6 } from "../address.ts";

describe("isBlockedAddress", () => {
  const blocked = [
    ["loopback", "127.0.0.1"],
    ["loopback, high", "127.255.255.254"],
    ["private 10/8", "10.1.2.3"],
    ["private 172.16/12", "172.31.255.255"],
    ["private 192.168/16", "192.168.0.1"],
    ["link-local", "169.254.1.1"],
    ["cloud metadata", "169.254.169.254"],
    ["carrier-grade NAT", "100.64.0.1"],
    ["this network", "0.0.0.0"],
    ["documentation", "192.0.2.10"],
    ["benchmarking", "198.18.0.1"],
    ["multicast", "224.0.0.1"],
    ["broadcast", "255.255.255.255"],
    ["IPv6 loopback", "::1"],
    ["IPv6 unspecified", "::"],
    ["IPv6 unique local", "fd00::1"],
    ["IPv6 link-local", "fe80::1"],
    ["IPv6 multicast", "ff02::1"],
    ["IPv6 bracketed loopback", "[::1]"],
    ["IPv4-mapped loopback", "::ffff:127.0.0.1"],
    ["IPv4-mapped metadata, hex", "::ffff:a9fe:a9fe"],
    ["NAT64", "64:ff9b::a9fe:a9fe"],
    ["6to4", "2002:7f00:1::1"],
    ["Teredo", "2001:0:4136:e378::1"],
    ["IPv6 documentation", "2001:db8::1"],
    ["garbage", "not-an-ip"],
    ["too many groups", "1:2:3:4:5:6:7:8:9"],
  ] as const;
  it.each(blocked)("blocks %s (%s)", (_, ip) => expect(isBlockedAddress(ip)).toBe(true));

  const allowed = [
    ["public IPv4", "93.184.215.14"],
    ["public IPv4 near private", "172.32.0.1"],
    ["public IPv6", "2606:4700:4700::1111"],
    ["IPv4-mapped public", "::ffff:8.8.8.8"],
  ] as const;
  it.each(allowed)("allows %s (%s)", (_, ip) => expect(isBlockedAddress(ip)).toBe(false));
});

describe("parseV6", () => {
  it("expands :: and a dotted tail", () => {
    expect(parseV6("::ffff:1.2.3.4")).toEqual([0, 0, 0, 0, 0, 0xffff, 0x0102, 0x0304]);
    expect(parseV6("2001:db8::1")).toEqual([0x2001, 0xdb8, 0, 0, 0, 0, 0, 1]);
    expect(parseV6("1:2:3:4:5:6:7:8")).toEqual([1, 2, 3, 4, 5, 6, 7, 8]);
  });
  it("rejects malformed input", () => {
    expect(parseV6("1::2::3")).toBeUndefined();
    expect(parseV6("12345::")).toBeUndefined();
    expect(parseV6("1.2.3.4")).toBeUndefined();
  });
});
