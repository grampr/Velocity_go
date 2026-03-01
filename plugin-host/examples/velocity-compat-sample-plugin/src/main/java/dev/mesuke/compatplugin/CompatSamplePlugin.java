package dev.mesuke.compatplugin;

import com.velocitypowered.api.event.Subscribe;
import com.velocitypowered.api.event.PostOrder;
import com.velocitypowered.api.event.connection.PreLoginEvent;
import com.velocitypowered.api.event.player.ServerPreConnectEvent;
import com.velocitypowered.api.plugin.Plugin;
import com.velocitypowered.api.proxy.ProxyServer;

@Plugin(id = "compat-sample", name = "CompatSample", version = "0.1.0")
public final class CompatSamplePlugin {
  private final ProxyServer proxy;

  public CompatSamplePlugin(ProxyServer proxy) {
    this.proxy = proxy;
  }

  @Subscribe(order = PostOrder.NORMAL)
  public void onPreLogin(PreLoginEvent event) {
    System.err.println("[compat-sample] user=" + event.getUsername() + " from=" + event.getRemoteAddress());
  }

  @Subscribe(order = PostOrder.LATE)
  public void onServerPreConnect(ServerPreConnectEvent event) {
    String host = event.getServerAddress();
    if (host != null && host.toLowerCase().endsWith(".compat.local")) {
      event.setTargetBackend("compat");
    }
  }
}
