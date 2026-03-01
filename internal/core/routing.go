package core

import (
	"strings"

	"github.com/mesuke/velocity-go/internal/config"
)

type routeDecision struct {
	Backend string
	Reason  string
}

func selectBackend(defaultBackend string, rules []config.RouteRule, host string, username string) routeDecision {
	host = strings.ToLower(strings.TrimSpace(host))
	for _, rule := range rules {
		if rule.Backend == "" {
			continue
		}
		if !routeMatches(rule, host, username) {
			continue
		}
		return routeDecision{Backend: rule.Backend, Reason: buildRouteReason(rule)}
	}
	return routeDecision{Backend: defaultBackend, Reason: "default listener backend"}
}

func routeMatches(rule config.RouteRule, host string, username string) bool {
	if rule.HostEquals != "" && host != strings.ToLower(rule.HostEquals) {
		return false
	}
	if rule.HostSuffix != "" && !strings.HasSuffix(host, strings.ToLower(rule.HostSuffix)) {
		return false
	}
	if rule.UsernamePrefix != "" && !strings.HasPrefix(strings.ToLower(username), strings.ToLower(rule.UsernamePrefix)) {
		return false
	}
	return true
}

func buildRouteReason(rule config.RouteRule) string {
	parts := make([]string, 0, 3)
	if rule.HostEquals != "" {
		parts = append(parts, "host_equals="+rule.HostEquals)
	}
	if rule.HostSuffix != "" {
		parts = append(parts, "host_suffix="+rule.HostSuffix)
	}
	if rule.UsernamePrefix != "" {
		parts = append(parts, "username_prefix="+rule.UsernamePrefix)
	}
	if len(parts) == 0 {
		return "first route rule"
	}
	return strings.Join(parts, ",")
}
