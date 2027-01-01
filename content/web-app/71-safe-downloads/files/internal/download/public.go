package download

import "net/netip"

// notPublic are the IPv4 networks that aren't a part of the public internet.
var notPublic = networks(
	"0.0.0.0/8",       // "this" computer
	"10.0.0.0/8",      // private
	"100.64.0.0/10",   // inside of providers
	"127.0.0.0/8",     // the computer itself
	"169.254.0.0/16",  // next to it, such as the secrets of a cloud server
	"172.16.0.0/12",   // private, also Docker
	"192.0.0.0/24",    // special
	"192.0.2.0/24",    // for examples
	"192.168.0.0/16",  // private
	"198.18.0.0/15",   // for measuring
	"198.51.100.0/24", // for examples
	"203.0.113.0/24",  // for examples
	"224.0.0.0/4",     // to many at once
	"240.0.0.0/4",     // reserved
)

// With IPv6, only one part is public, with a few exceptions.
var (
	public6    = netip.MustParsePrefix("2000::/3")
	notPublic6 = networks("2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20")
)

func networks(all ...string) []netip.Prefix {
	var prefixes []netip.Prefix
	for _, network := range all {
		prefixes = append(prefixes, netip.MustParsePrefix(network))
	}
	return prefixes
}

// Public reports whether the target is a web server on the public internet.
func Public(target netip.AddrPort) bool {
	if target.Port() != 80 && target.Port() != 443 {
		return false
	}
	ip := target.Addr().Unmap() // IPv4 can hide in IPv6, as in ::ffff:127.0.0.1.
	forbidden := notPublic
	if ip.Is6() {
		if !public6.Contains(ip) {
			return false
		}
		forbidden = notPublic6
	}
	for _, network := range forbidden {
		if network.Contains(ip) {
			return false
		}
	}
	return true
}
