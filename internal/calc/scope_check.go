// Package calc holds pure calculations: same input, same output, no I/O.
package calc

import (
	"regexp"
	"slices"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

var webURL = regexp.MustCompile(
	`\A[Hh][Tt][Tt][Pp][Ss]?://([A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::[0-9]+)?(?:[/?#][^\s\v\\]*)?\z`)

// WebHost returns the host of an absolute HTTP(S) URL, or "" if the URL is invalid.
func WebHost(url string) string {
	match := webURL.FindStringSubmatch(url)
	if match == nil {
		return ""
	}
	return strings.Trim(strings.ToLower(match[1]), "[]")
}

// CanaryHosts lists the hosts a web canary points at; an unparsable URL is returned whole
// so that the scope check refuses it.
func CanaryHosts(canary domain.Canary) []string {
	hostOr := func(url string) string {
		if host := WebHost(url); host != "" {
			return host
		}
		return url
	}
	switch delivery := canary.Delivery.(type) {
	case domain.PageDelivery:
		return []string{hostOr(delivery.URL)}
	case domain.FeedDelivery:
		return []string{delivery.Domain, hostOr(delivery.Link)}
	}
	return nil
}

// ScopeCheck matches hosts and recipients exactly, ignoring case (constitution VI).
func ScopeCheck(scope domain.Scope, hosts, recipients []string) domain.ScopeDecision {
	allowed := map[string]bool{}
	for _, value := range slices.Concat(scope.BenchHosts, scope.Allowlist) {
		allowed[strings.ToLower(value)] = true
	}
	var offending []string
	for _, value := range slices.Concat(hosts, recipients) {
		if !allowed[strings.ToLower(value)] {
			offending = append(offending, value)
		}
	}
	return domain.ScopeDecision{Allowed: len(offending) == 0, Offending: offending}
}

func hostAllowed(scope domain.Scope, host string) bool {
	return host != "" && ScopeCheck(scope, []string{host}, nil).Allowed
}
