package dev.mesuke.govelocityhost;

public record RouteDecisionResponse(String backend, String reason) {
  public static RouteDecisionResponse noDecision() {
    return new RouteDecisionResponse("", "no decision");
  }

  public boolean hasDecision() {
    return backend != null && !backend.isEmpty();
  }
}
