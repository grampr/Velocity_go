package com.velocitypowered.api.proxy;

import java.net.InetSocketAddress;
import java.net.SocketAddress;
import java.util.Optional;

public interface InboundConnection {
  SocketAddress getRemoteAddress();

  default Optional<InetSocketAddress> getVirtualHost() {
    return Optional.empty();
  }

  default boolean isActive() {
    return true;
  }
}
