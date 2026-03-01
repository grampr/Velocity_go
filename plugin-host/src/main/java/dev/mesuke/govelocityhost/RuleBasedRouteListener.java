package dev.mesuke.govelocityhost;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

final class RuleBasedRouteListener implements HostListener {
  private final List<RouteRule> rules;

  private RuleBasedRouteListener(List<RouteRule> rules) {
    this.rules = rules;
  }

  static RuleBasedRouteListener fromEnv(String envName) {
    String raw = System.getenv(envName);
    return new RuleBasedRouteListener(parseRoutes(raw));
  }

  @Override
  public RouteDecisionResponse decideBackend(RouteDecisionRequest req) {
    String user = req.username().toLowerCase(Locale.ROOT);
    String host = req.serverAddress().toLowerCase(Locale.ROOT);

    for (RouteRule rule : rules) {
      if (rule.matches(user, host)) {
        return new RouteDecisionResponse(rule.backend(), "plugin-host rule: " + rule.describe());
      }
    }
    return RouteDecisionResponse.noDecision();
  }

  private static List<RouteRule> parseRoutes(String raw) {
    List<RouteRule> parsed = new ArrayList<>();
    if (raw == null || raw.trim().isEmpty()) {
      return parsed;
    }

    String[] entries = raw.split(",");
    for (String entryRaw : entries) {
      String entry = entryRaw.trim();
      if (entry.isEmpty()) {
        continue;
      }

      int eq = entry.lastIndexOf('=');
      int colon = entry.indexOf(':');
      if (eq <= 0 || colon <= 0 || colon >= eq) {
        continue;
      }

      String kind = entry.substring(0, colon).trim();
      String value = entry.substring(colon + 1, eq).trim();
      String backend = entry.substring(eq + 1).trim();
      if (value.isEmpty() || backend.isEmpty()) {
        continue;
      }
      parsed.add(new RouteRule(kind, value.toLowerCase(Locale.ROOT), backend));
    }

    return parsed;
  }

  private record RouteRule(String kind, String value, String backend) {
    boolean matches(String username, String host) {
      return switch (kind) {
        case "username_prefix" -> username.startsWith(value);
        case "host_suffix" -> host.endsWith(value);
        case "host_equals" -> host.equals(value);
        default -> false;
      };
    }

    String describe() {
      return kind + ":" + value + "=>" + backend;
    }
  }
}
