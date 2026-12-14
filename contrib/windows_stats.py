#!/usr/bin/env python3
"""Rate distribution of a speedtest from its byte-count windows.

inonius_v3cli --json --window-bytes N records, for the download and the
upload, the time (t_us, µs since start_us) at which the bytes of all
streams together passed each multiple of N. This script turns that record
into the rate of every short bin (default 100 ms) and prints the
percentiles of those rates next to the mean.

The mean says how much was moved; p10 says how low the rate went for a
tenth of the test. Two links with the same mean can differ a lot here:
a steady link has p10 close to the mean, a link that keeps losing packets
and recovering (for example a shallow buffer at the bottleneck) has a
p10 far below it.

Usage:
  inonius_v3cli --json --window-bytes 1048576 > result.json
  windows_stats.py result.json [--bin-ms 100] [--skip-s 1.5]

The input can be the whole --json output or just its "windows" object.
Python 3 standard library only.
"""
import argparse
import bisect
import json
import sys


def find_windows(obj, path="$"):
    """Yield (path, windows) for every object holding window_bytes."""
    if isinstance(obj, dict):
        if "window_bytes" in obj:
            yield path, obj
            return
        for k, v in obj.items():
            yield from find_windows(v, "%s.%s" % (path, k))
    elif isinstance(obj, list):
        for i, v in enumerate(obj):
            yield from find_windows(v, "%s[%d]" % (path, i))


def cumulative(window, window_bytes):
    """(time µs, bytes) points of the byte count, from (0, 0) to the end."""
    ts = [0] + list(window["t_us"])
    bs = [i * window_bytes for i in range(len(ts))]
    end = window.get("duration_us")
    if end and end > ts[-1]:
        ts.append(end)
        bs.append(window.get("total_bytes", bs[-1]))
    return ts, bs


def bytes_at(ts, bs, t):
    """Bytes moved by time t, linear between the recorded points."""
    i = bisect.bisect_right(ts, t)
    if i == 0:
        return 0.0
    if i >= len(ts):
        return float(bs[-1])
    t0, t1, b0, b1 = ts[i - 1], ts[i], bs[i - 1], bs[i]
    return b0 + (b1 - b0) * (t - t0) / (t1 - t0) if t1 > t0 else float(b1)


def percentile(sorted_vals, q):
    """Linear interpolation between closest ranks (as numpy's default)."""
    if not sorted_vals:
        return float("nan")
    pos = (len(sorted_vals) - 1) * q
    lo = int(pos)
    hi = min(lo + 1, len(sorted_vals) - 1)
    return sorted_vals[lo] + (sorted_vals[hi] - sorted_vals[lo]) * (pos - lo)


def stats(window, window_bytes, bin_us, skip_us):
    ts, bs = cumulative(window, window_bytes)
    end = ts[-1]
    rates = []
    t = skip_us
    while t + bin_us <= end:
        moved = bytes_at(ts, bs, t + bin_us) - bytes_at(ts, bs, t)
        rates.append(moved * 8 / bin_us)  # bit/µs = Mbit/s
        t += bin_us
    if not rates:
        return None
    steady = (bytes_at(ts, bs, t) - bytes_at(ts, bs, skip_us)) * 8 / (t - skip_us)
    whole = bs[-1] * 8 / end if end else float("nan")
    srt = sorted(rates)
    # time one window takes at the mean rate: bins shorter than this are
    # interpolated, not measured
    resolution_ms = window_bytes * 8 / whole / 1000 if whole else float("nan")
    return {
        "mean_mbps": whole,
        "steady_mean_mbps": steady,
        "p10_mbps": percentile(srt, 0.10),
        "median_mbps": percentile(srt, 0.50),
        "p90_mbps": percentile(srt, 0.90),
        "min_mbps": srt[0],
        "bins": len(rates),
        "resolution_ms": resolution_ms,
    }


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("file", nargs="?", help="inonius_v3cli --json output (default stdin)")
    ap.add_argument("--bin-ms", type=float, default=100, help="bin length (default 100 ms)")
    ap.add_argument("--skip-s", type=float, default=1.5,
                    help="seconds left out at the start (TCP slow start; default 1.5)")
    ap.add_argument("--json", action="store_true", help="print JSON instead of a table")
    a = ap.parse_args()
    data = json.load(open(a.file) if a.file else sys.stdin)
    out = []
    for path, w in find_windows(data):
        for direction in ("download", "upload"):
            if not w.get(direction):
                continue
            s = stats(w[direction], w["window_bytes"], a.bin_ms * 1000, a.skip_s * 1e6)
            if s:
                out.append(dict(path=path, direction=direction, **s))
    if not out:
        sys.exit("no windows found (run inonius_v3cli with --json --window-bytes N)")
    if a.json:
        print(json.dumps(out, indent=2))
        return
    print("%-9s %7s %7s %7s %7s %7s %7s  %s" % (
        "", "mean", "steady", "p10", "median", "p90", "min", "(Mbit/s; bins, resolution)"))
    for s in out:
        print("%-9s %7.0f %7.0f %7.0f %7.0f %7.0f %7.0f  (%d x %g ms, %.0f ms)" % (
            s["direction"], s["mean_mbps"], s["steady_mean_mbps"], s["p10_mbps"],
            s["median_mbps"], s["p90_mbps"], s["min_mbps"], s["bins"], a.bin_ms,
            s["resolution_ms"]))


if __name__ == "__main__":
    main()
