package dev.mesuke.govelocityhost;

final class LoggingListener implements HostListener {
  @Override
  public void onProxyInitialize() {
    HostRuntime.log("event=ProxyInitializeEvent");
  }

  @Override
  public void onProxyShutdown() {
    HostRuntime.log("event=ProxyShutdownEvent");
  }

  @Override
  public void onConnectionHandshake(ConnectionHandshakeEvent event) {
    HostRuntime.log("event=ConnectionHandshakeEvent"
        + " user_addr=" + event.remoteAddr()
        + " host=" + event.serverAddress()
        + " port=" + event.serverPort()
        + " protocol=" + event.protocolVersion()
        + " next_state=" + event.nextState());
  }

  @Override
  public void onListenerBound(ListenerBoundEvent event) {
    HostRuntime.log("event=ListenerBoundEvent bind=" + event.bind()
        + " type=" + event.listenerType()
        + " backend=" + event.backend());
  }

  @Override
  public void onPreLogin(PreLoginEvent event) {
    HostRuntime.log("event=PreLoginEvent user=" + event.username());
  }

  @Override
  public void onPostLogin(PostLoginEvent event) {
    HostRuntime.log("event=PostLoginEvent user=" + event.username());
  }

  @Override
  public void onServerPreConnect(ServerPreConnectEvent event) {
    HostRuntime.log("event=ServerPreConnectEvent user=" + event.username()
        + " target=" + event.targetBackend());
  }

  @Override
  public void onDisconnect(DisconnectEvent event) {
    String reason = event.reason();
    if (reason == null || reason.isBlank()) {
      reason = "unknown";
    }
    HostRuntime.log("event=DisconnectEvent user_addr=" + event.remoteAddr() + " reason=" + reason);
  }
}
