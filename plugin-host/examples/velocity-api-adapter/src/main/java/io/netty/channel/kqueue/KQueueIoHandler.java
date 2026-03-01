package io.netty.channel.kqueue;

import io.netty.channel.IoHandlerFactory;

public final class KQueueIoHandler {
  private KQueueIoHandler() {}

  public static IoHandlerFactory newFactory() {
    return NoopIoHandler::new;
  }

  private static final class NoopIoHandler implements io.netty.channel.IoHandler {}
}
