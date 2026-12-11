package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"

	"github.com/spf13/cobra"

	"github.com/mxssl/dns/output"
	"github.com/mxssl/dns/queries"
)

// recordTypes lists the record types supported by the DNS-LG API.
// Each entry becomes a subcommand named after the record type.
var recordTypes = []struct {
	name  string
	short string
}{
	{"a", "Get Host Address (A records)"},
	{"aaaa", "Get IPv6 Host Address (AAAA records)"},
	{"cert", "Get Certificate (CERT records)"},
	{"cname", "Get Canonical Name (CNAME records)"},
	{"dhcid", "Get DHCP Identifier (DHCID records)"},
	{"dlv", "Get DNSSEC Lookaside Validation record (DLV records)"},
	{"dname", "Get Delegation name (DNAME records)"},
	{"dnskey", "Get DNS Key record (DNSKEY records)"},
	{"ds", "Get Delegation Signer (DS records)"},
	{"hinfo", "Get Host Information (HINFO records)"},
	{"hip", "Get Host Identity Protocol (HIP records)"},
	{"ipseckey", "Get IPSec Key (IPSECKEY records)"},
	{"kx", "Get Key eXchanger record (KX records)"},
	{"loc", "Get Location record (LOC records)"},
	{"mx", "Get Mail Exchange record (MX records)"},
	{"naptr", "Get Name Authority Pointer (NAPTR records)"},
	{"ns", "Get Name Servers (NS records)"},
	{"nsec", "Get Next-Secure record (NSEC records)"},
	{"nsec3", "Get NSEC record version 3 (NSEC3 records)"},
	{"nsec3param", "Get NSEC3 parameters (NSEC3PARAM records)"},
	{"opt", "Get Option record (OPT records)"},
	{"ptr", "Get Pointer record (PTR records)"},
	{"rrsig", "Get Resource Records Signature (RRSIG records)"},
	{"soa", "Get Start of Authority (SOA record)"},
	{"spf", "Get Sender Policy Framework (SPF records)"},
	{"srv", "Get Service Locator (SRV records)"},
	{"sshfp", "Get SSH Public Key Fingerprint (SSHFP records)"},
	{"ta", "Get DNSSEC Trust Authorities (TA records)"},
	{"talink", "Get Trust Anchor LINK (TALINK records)"},
	{"tlsa", "Get TLSA records"},
	{"txt", "Get Text record (TXT records)"},
}

func init() {
	for _, rt := range recordTypes {
		rootCmd.AddCommand(&cobra.Command{
			Use:   rt.name + " <domain>",
			Short: rt.short,
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				b, err := queries.Record(cmd.Context(), resolver, rt.name, args[0])
				return printResult(cmd, b, err)
			},
		})
	}

	rootCmd.AddCommand(
		reverseCmd("rptr4", "Get reverse (PTR) record for an IPv4 address", netip.Addr.Is4, "IPv4"),
		reverseCmd("rptr6", "Get reverse (PTR) record for an IPv6 address", netip.Addr.Is6, "IPv6"),
	)
}

func reverseCmd(name, short string, valid func(netip.Addr) bool, family string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <ip>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr, err := netip.ParseAddr(args[0])
			if err != nil || !valid(addr) {
				return fmt.Errorf("%q is not a valid %s address", args[0], family)
			}
			b, err := queries.ReversePTR(cmd.Context(), resolver, addr.WithZone("").String())
			return printResult(cmd, b, err)
		},
	}
}

// printResult prints a successful answer, or the JSON error body the API
// returned alongside a failure, and passes err through.
func printResult(cmd *cobra.Command, b []byte, err error) error {
	if apiErr, ok := errors.AsType[*queries.APIError](err); ok {
		if apiErr.Body != nil {
			if perr := output.Print(cmd.OutOrStdout(), apiErr.Body, raw); perr != nil {
				return errors.Join(err, perr)
			}
		} else if apiErr.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w (unknown resolver %q or invalid name?)", err, resolver)
		}
		return err
	}
	if err != nil {
		return err
	}
	return output.Print(cmd.OutOrStdout(), b, raw)
}
