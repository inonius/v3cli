# inonius_v3cli

inonius_v3cli is a command line tool for [inonius speedtest](https://inonius.net) v3.


```bash
inonius_v3cli <version>

Usage:
  inonius_v3cli [flags]

Flags:
  -c, --config string          --config <CONFIG_PATH> YML, TOML and JSON are available. (default ./config.yml)
  -d, --debug                  Debug mode
      --deviceid string        custom device id (default: hostname based generate)
  -e, --endpoint string        Use: client --endpoint <ENDPOINT> (default "https://api.inonius.net")
  -?, --help                   Show help
      --icmp                   Use ICMP ping (default: http ping)
  -k, --ignore-tls-error       Ignore tls error
  -i, --interface string       Interface Name
  -4, --ipv4                   Force IPv4
      --ipv4-endpoint string   Use: client --ipv4-endpoint <ENDPOINT> (default "https://ipv4-api.inonius.net")
  -6, --ipv6                   Force IPv6
      --ipv6-endpoint string   Use: client --ipv4-endpoint <ENDPOINT> (default "https://ipv6-api.inonius.net")
      --json                   Json mode
  -O, --orgtag string          OrgTag if you have
  -q, --quiet                  Quiet mode
      --results-url string     Base URL of the result images, e.g. https://librespeed.example.com/results/ (default: the server used for the test)
  -s, --source string          Source address
  -v, --version                version for inonius_v3cli
      --window-bytes int       With --json, record the time at every this many bytes of the download/upload (all streams), e.g. 1048576; 0: off
```


<details>
<summary>Json output example:</summary>
  
```json
{
    "timestamp": 1734670201,
    "ipv4_available": true,
    "ipv6_available": true,
    "ipv4_info": {
        "ip": "203.0.113.133",
        "port": 59892,
        "is_ipv4": true,
        "org": "AS64512 Alice Corp."
    },
    "ipv6_info": {
        "ip": "3fff:1:0:1001::200e:20",
        "port": 26811,
        "is_ipv4": false,
        "org": "AS64513 Bob Inc."
    },
    "result": [
        {
            "speedtest_type": "IPv4",
            "timestamp": 1734671365,
            "server": "ipv4-librespeed2",
            "upload": 114.76,
            "download": 67.23,
            "ping": 7,
            "jitter": 0.53,
            "packet_loss_download": 0.31,
            "packet_loss_upload": 0.61,
            "hops": 9,
            "result_url": "https://ipv4-librespeed2.inonius.net/results/?id=01JFGZ0M3V5X8Q2T7R9WBNC4DE"
        },
        {
            "speedtest_type": "IPv6",
            "timestamp": 1734671365,
            "server": "ipv6-librespeed1",
            "upload": 34.86,
            "download": 49.2,
            "ping": 94.82,
            "jitter": 26.05,
            "packet_loss_download": 0.25,
            "packet_loss_upload": 0.22,
            "hops": 11,
            "result_url": "https://ipv6-librespeed2.inonius.net/results/?id=01JFGZ2B7K4N6P8S0VXYA1C3EF"
        }
    ]
}
```

`packet_loss_download`, `packet_loss_upload` (%) and `hops` are observed on the server side, and omitted when they are not available.
`result_url` is the image of the result.
</details>
