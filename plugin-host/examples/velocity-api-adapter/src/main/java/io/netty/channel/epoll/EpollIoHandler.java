package io.netty.channel.epoll;

import io.netty.channel.IoHandlerFactory;

public final class EpollIoHandler {
  private EpollIoHandler() {}

  public static IoHandlerFactory newFactory() {
    return NoopIoHandler::new;
  }

  private static final class NoopIoHandler implements io.netty.channel.IoHandler {}
}
