package dev.mesuke.govelocityhost;

public record RouteDecisionRequest(
    String remoteAddr,
    String username,
    String serverAddress,
    String defaultBackend,
    String candidateBackend
) {}
