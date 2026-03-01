package com.velocitypowered.api.event.connection;

import com.velocitypowered.api.proxy.InboundConnection;

import java.net.InetSocketAddress;
import java.net.SocketAddress;

public final class PreLoginEvent {
  private final String username;
  private final String remoteAddress;
  private final InboundConnection connection;

  public PreLoginEvent(String username, String remoteAddress) {
    this.username = username;
    this.remoteAddress = remoteAddress;
    this.connection = new BasicInboundConnection(remoteAddress);
  }

  public String getUsername() {
    return username;
  }

  public String getRemoteAddress() {
    return remoteAddress;
  }

  public InboundConnection getConnection() {
    return connection;
  }

  private static final class BasicInboundConnection implements InboundConnection {
    private final SocketAddress remoteAddress;

    private BasicInboundConnection(String remoteAddress) {
      this.remoteAddress = parseAddress(remoteAddress);
    }

    @Override
    public SocketAddress getRemoteAddress() {
      return remoteAddress;
    }

    private static SocketAddress parseAddress(String raw) {
      if (raw == null || raw.isBlank()) {
        return new InetSocketAddress("0.0.0.0", 0);
      }
      int idx = raw.lastIndexOf(':');
      if (idx <= 0 || idx >= raw.length()-1) {
        return new InetSocketAddress(raw, 0);
      }
      String host = raw.substring(0, idx);
      String portRaw = raw.substring(idx + 1);
      try {
        return new InetSocketAddress(host, Integer.parseInt(portRaw));
      } catch (NumberFormatException ignored) {
        return new InetSocketAddress(host, 0);
      }
    }
  }
}
