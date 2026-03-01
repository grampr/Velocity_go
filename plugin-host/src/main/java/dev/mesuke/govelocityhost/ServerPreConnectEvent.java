package dev.mesuke.govelocityhost;

public record ServerPreConnectEvent(
    String remoteAddr,
    String username,
    String serverAddress,
    String defaultBackend,
    String targetBackend,
    String routeReason
) {}
