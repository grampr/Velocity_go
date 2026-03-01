package com.velocitypowered.proxy.network;

public enum TransportType {
  NIO,
  EPOLL,
  KQUEUE,
  IO_URING;

  public static TransportType bestType() {
    return NIO;
  }
}
