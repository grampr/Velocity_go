package dev.mesuke.examples;

import dev.mesuke.govelocityhost.HostListener;
import dev.mesuke.govelocityhost.RouteDecisionRequest;
import dev.mesuke.govelocityhost.RouteDecisionResponse;

public final class AdminRouteListener implements HostListener {
  @Override
  public RouteDecisionResponse decideBackend(RouteDecisionRequest req) {
    String username = req.username();
    if (username == null) {
      return RouteDecisionResponse.noDecision();
    }

    if (username.toLowerCase().startsWith("admin")) {
      return new RouteDecisionResponse("staff", "external plugin: admin prefix -> staff");
    }
    return RouteDecisionResponse.noDecision();
  }
}
