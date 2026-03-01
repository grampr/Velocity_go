package com.velocitypowered.api.event.player;

public final class ServerPreConnectEvent {
  private final String username;
  private final String serverAddress;
  private final String defaultBackend;
  private String targetBackend;

  public ServerPreConnectEvent(String username, String serverAddress, String defaultBackend, String targetBackend) {
    this.username = username;
    this.serverAddress = serverAddress;
    this.defaultBackend = defaultBackend;
    this.targetBackend = targetBackend;
  }

  public String getUsername() {
    return username;
  }

  public String getServerAddress() {
    return serverAddress;
  }

  public String getDefaultBackend() {
    return defaultBackend;
  }

  public String getTargetBackend() {
    return targetBackend;
  }

  public void setTargetBackend(String targetBackend) {
    this.targetBackend = targetBackend;
  }
}
