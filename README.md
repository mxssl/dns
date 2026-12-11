# dns

`dns` is a small CLI for the [DNS-LG API](http://www.dns-lg.com): look up any
DNS record type through a choice of public resolvers and get the answer as JSON.

```sh
dns a github.com
{
    "question": [
        {
            "name": "github.com.",
            "type": "A",
            "class": "IN"
        }
    ],
    "answer": [
        {
            "name": "github.com.",
            "type": "A",
            "class": "IN",
            "ttl": 60,
            "rdlength": 4,
            "rdata": "140.82.113.4"
        }
    ]
}
```

## Install

### Prebuilt binaries

Binaries for Linux and macOS (amd64 and arm64) are attached to every
[GitHub release](https://github.com/mxssl/dns/releases/latest).

```sh
# Pick one of: linux_amd64, linux_arm64, darwin_amd64, darwin_arm64
PLATFORM=linux_amd64
curl -fsSLO "https://github.com/mxssl/dns/releases/latest/download/dns_${PLATFORM}.tar.gz"
tar -xzf "dns_${PLATFORM}.tar.gz" dns
sudo install -m 0755 dns /usr/local/bin/dns
rm "dns_${PLATFORM}.tar.gz" dns
```

Checksums for every archive are published in `checksums.txt` on the release page.

### Go

Requires Go 1.27.5 or newer.

```sh
go install github.com/mxssl/dns@latest
```

### Docker

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to
[Docker Hub](https://hub.docker.com/r/mxssl/dns). They are built on a
[distroless](https://github.com/GoogleContainerTools/distroless) base and run as
a non-root user.

```sh
docker container run --rm mxssl/dns:latest dns a go.dev
```

## Usage

```bash
dns is a CLI for the DNS-LG API (http://www.dns-lg.com).

Usage:
  dns [command]

Available Commands:
  a           Get Host Address (A records)
  aaaa        Get IPv6 Host Address (AAAA records)
  cert        Get Certificate (CERT records)
  cname       Get Canonical Name (CNAME records)
  completion  Generate the autocompletion script for the specified shell
  dhcid       Get DHCP Identifier (DHCID records)
  dlv         Get DNSSEC Lookaside Validation record (DLV records)
  dname       Get Delegation name (DNAME records)
  dnskey      Get DNS Key record (DNSKEY records)
  ds          Get Delegation Signer (DS records)
  help        Help about any command
  hinfo       Get Host Information (HINFO records)
  hip         Get Host Identity Protocol (HIP records)
  ipseckey    Get IPSec Key (IPSECKEY records)
  kx          Get Key eXchanger record (KX records)
  loc         Get Location record (LOC records)
  mx          Get Mail Exchange record (MX records)
  naptr       Get Name Authority Pointer (NAPTR records)
  ns          Get Name Servers (NS records)
  nsec        Get Next-Secure record (NSEC records)
  nsec3       Get NSEC record version 3 (NSEC3 records)
  nsec3param  Get NSEC3 parameters (NSEC3PARAM records)
  opt         Get Option record (OPT records)
  ptr         Get Pointer record (PTR records)
  rptr4       Get reverse (PTR) record for an IPv4 address
  rptr6       Get reverse (PTR) record for an IPv6 address
  rrsig       Get Resource Records Signature (RRSIG records)
  soa         Get Start of Authority (SOA record)
  spf         Get Sender Policy Framework (SPF records)
  srv         Get Service Locator (SRV records)
  sshfp       Get SSH Public Key Fingerprint (SSHFP records)
  ta          Get DNSSEC Trust Authorities (TA records)
  talink      Get Trust Anchor LINK (TALINK records)
  tlsa        Get TLSA records
  txt         Get Text record (TXT records)
  version     Print the version number of dns

Flags:
  -h, --help[=true|false]   help for dns
      --raw[=true|false]    Raw output without color
  -r, --resolver string     DNS resolver to use (cloudflare, google1, google2, he, opendns1, opendns2, quad9) (default "google1")

Use "dns [command] --help" for more information about a command.
```

## Examples

```sh
dns a go.dev
{
    "question": [
        {
            "name": "go.dev.",
            "type": "A",
            "class": "IN"
        }
    ],
    "answer": [
        {
            "name": "go.dev.",
            "type": "A",
            "class": "IN",
            "ttl": 300,
            "rdlength": 4,
            "rdata": "216.239.34.21"
        },
        {
            "name": "go.dev.",
            "type": "A",
            "class": "IN",
            "ttl": 300,
            "rdlength": 4,
            "rdata": "216.239.32.21"
        },
        {
            "name": "go.dev.",
            "type": "A",
            "class": "IN",
            "ttl": 300,
            "rdlength": 4,
            "rdata": "216.239.36.21"
        },
        {
            "name": "go.dev.",
            "type": "A",
            "class": "IN",
            "ttl": 300,
            "rdlength": 4,
            "rdata": "216.239.38.21"
        }
    ]
}
```

More examples:

```sh
dns mx gmail.com -r cloudflare   # MX records via Cloudflare
dns rptr4 8.8.8.8                # reverse lookup for an IPv4 address
dns rptr6 2001:4860:4860::8888   # reverse lookup for an IPv6 address
dns txt go.dev --raw | jq .      # uncolored output, handy for piping
```

If the lookup fails (for example `NXDOMAIN`), the error returned by the API is
printed and `dns` exits with status 1.

## Resolvers

`google1` is used by default. Pick another one with `-r`/`--resolver`:

| Name       | IP             |
| ---------- | -------------- |
| cloudflare | 1.1.1.1        |
| google1    | 8.8.8.8        |
| google2    | 8.8.4.4        |
| he         | 74.82.42.42    |
| opendns1   | 208.67.222.222 |
| opendns2   | 208.67.220.220 |
| quad9      | 9.9.9.9        |

## Development

Requirements: Go 1.27.5+, [golangci-lint](https://golangci-lint.run), Docker
(for image targets) and optionally [Mage](https://github.com/magefile/mage),
which is used as an alternative to `make`.

```sh
go test -race ./...
golangci-lint run
go build -o dns .
```

Mage targets:

```sh
mage -l
Targets:
  build                  the app
  clean                  delete compiled binary
  dockerBuild            build container with latest tag
  dockerRelease          build and push container to the registry
  dockerTestRun          test run latest container
  gitHubRelease          run goreleaser
  gitHubReleaseDryRun    goreleaser dry run
  lint                   the app
```

## Releasing

Push a `v*` tag. GitHub Actions runs the linter and tests, publishes binaries
with [GoReleaser](https://goreleaser.com) and pushes a multi-arch image to
Docker Hub.

## License

[Apache 2.0](LICENSE)
