package dev.mesuke.velocityadapter.api;

public final class ServerPreConnectContext {
  private final String remoteAddr;
  private final String username;
  private final String serverAddress;
  private final String defaultBackend;
  private String targetBackend;
  private String routeReason;

  public ServerPreConnectContext(
      String remoteAddr,
      String username,
      String serverAddress,
      String defaultBackend,
      String targetBackend,
      String routeReason
  ) {
    this.remoteAddr = remoteAddr;
    this.username = username;
    this.serverAddress = serverAddress;
    this.defaultBackend = defaultBackend;
    this.targetBackend = targetBackend;
    this.routeReason = routeReason;
  }

  public String remoteAddr() {
    return remoteAddr;
  }

  public String username() {
    return username;
  }

  public String serverAddress() {
    return serverAddress;
  }

  public String defaultBackend() {
    return defaultBackend;
  }

  public String targetBackend() {
    return targetBackend;
  }

  public String routeReason() {
    return routeReason;
  }

  public void setTargetBackend(String targetBackend) {
    this.targetBackend = targetBackend;
  }

  public void setRouteReason(String routeReason) {
    this.routeReason = routeReason;
  }
}
