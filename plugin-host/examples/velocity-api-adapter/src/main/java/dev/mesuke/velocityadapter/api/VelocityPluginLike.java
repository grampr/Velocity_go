package dev.mesuke.velocityadapter.api;

public interface VelocityPluginLike {
  default void onProxyInitialize(ProxyServerFacade proxy) {}
  default void onPreLogin(LoginContext context) {}
  default void onServerPreConnect(ServerPreConnectContext context) {}
}
