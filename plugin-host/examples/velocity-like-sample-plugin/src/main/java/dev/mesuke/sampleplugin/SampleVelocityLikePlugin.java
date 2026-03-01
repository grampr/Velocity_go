package dev.mesuke.sampleplugin;

import dev.mesuke.velocityadapter.api.LoginContext;
import dev.mesuke.velocityadapter.api.ProxyServerFacade;
import dev.mesuke.velocityadapter.api.ServerPreConnectContext;
import dev.mesuke.velocityadapter.api.VelocityPluginLike;

public final class SampleVelocityLikePlugin implements VelocityPluginLike {
  private final ProxyServerFacade proxy;

  public SampleVelocityLikePlugin(ProxyServerFacade proxy) {
    this.proxy = proxy;
  }

  @Override
  public void onProxyInitialize(ProxyServerFacade proxy) {
    proxy.logInfo("SampleVelocityLikePlugin initialized on " + proxy.getProxyName());
  }

  @Override
  public void onPreLogin(LoginContext context) {
    proxy.logInfo("PreLogin user=" + context.username() + " from=" + context.remoteAddr());
  }

  @Override
  public void onServerPreConnect(ServerPreConnectContext context) {
    String host = context.serverAddress();
    if (host != null && host.toLowerCase().endsWith(".dev.local")) {
      context.setTargetBackend("dev");
      context.setRouteReason("sample-plugin host suffix .dev.local");
    }
  }
}
