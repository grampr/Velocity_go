package dev.mesuke.govelocityhost;

public record ConnectionHandshakeEvent(
    String remoteAddr,
    String listener,
    int protocolVersion,
    String serverAddress,
    int serverPort,
    int nextState
) {}
