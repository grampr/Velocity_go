package dev.mesuke.govelocityhost;

public record DisconnectEvent(String remoteAddr, String reason) {}
