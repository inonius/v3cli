# Byte-count windows: what they are for

`--window-bytes N` (with `--json`) adds a `windows` object to each result:
for the download and the upload, the time at which the bytes of all streams
together passed each multiple of N.

```json
"windows": {
  "window_bytes": 1048576, "streams": 3, "duration_s": 15,
  "post_columns": ["conn", "start_us", "end_us", "bytes", "status"],
  "download": { "start_us": 1797003402000000, "duration_us": 15600201,
                "total_bytes": 1667203072, "t_us": [74246, 85975, ...] },
  "upload":   { "start_us": ..., "duration_us": ..., "total_bytes": ...,
                "t_us": [...],
                "posts": [[0, 24662, 101320, 1048576, 200], ...] }
}
```

Times are µs since `start_us` (Unix time, µs). A fixed byte step keeps the
record the same size and the same relative precision on a 10 Mbit/s line and
on a 10 Gbit/s one.

## Why: the mean hides how the rate behaves

[`windows_stats.py`](windows_stats.py) cuts the record into 100 ms bins and
prints the percentiles of their rates. The two samples here are 1 Gbit/s
access lines measured with the same client settings (3 streams, 15 s). Only
the windows are kept; nothing identifies the sites.

```
$ ./windows_stats.py samples/site-a-1g-rtt10ms.json      # RTT 10 ms
             mean  steady     p10  median     p90     min
download      855     858     679     911     941     551
upload        902     938     912     947     954     906

$ ./windows_stats.py samples/site-b-1g-rtt3ms.json       # RTT 3 ms
             mean  steady     p10  median     p90     min
download      939     940     939     940     941     921
upload        903     937     889     943     982     844
```

Site B's download sits at line rate: p10 is the mean. Site A's mean is
"only" 9 % lower, but for a tenth of the test the download ran below
680 Mbit/s and at worst at 551. The test moves along well at times (p90 at
line rate) and then collapses: a sign of repeated loss and recovery, not of
a slower path. In this case the suspect was a shallow buffer at the
bottleneck, where a fast sender's bursts meet the 1 Gbit/s access port: the
longer the RTT, the longer each recovery takes. The upload of the same line,
where the client's own 1 Gbit/s interface is the bottleneck, stays flat (p10
912), which points at the download path and not at the line.

A single mean cannot tell these cases apart; p10 next to the mean can, and
it is also the number closest to what an interactive user feels (video,
calls).

## Notes

- `--skip-s` (default 1.5 s) leaves TCP slow start out of the percentiles.
- `resolution_ms` is the time one window takes at the mean rate. Bins
  shorter than that are interpolated between records, not measured: site B
  was recorded with 10 MiB windows (about 90 ms each), so its upload p90
  above line rate is that interpolation. 1 MiB is a good step for 1 Gbit/s.
- The upload is counted where the client writes to the socket, so short
  bins can run ahead of the line; `posts` (one row per upload POST:
  connection, start, end, bytes, HTTP status or 0 = failed) lets you count only what
  the server accepted.
