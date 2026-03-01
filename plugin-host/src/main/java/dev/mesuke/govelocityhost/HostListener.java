package dev.mesuke.govelocityhost;

public interface HostListener {
  default void onProxyInitialize() {}
  default void onProxyShutdown() {}
  default void onConnectionHandshake(ConnectionHandshakeEvent event) {}
  default void onListenerBound(ListenerBoundEvent event) {}
  default void onPreLogin(PreLoginEvent event) {}
  default void onPostLogin(PostLoginEvent event) {}
  default void onServerPreConnect(ServerPreConnectEvent event) {}
  default void onDisconnect(DisconnectEvent event) {}
  default RouteDecisionResponse decideBackend(RouteDecisionRequest req) { return RouteDecisionResponse.noDecision(); }
}
