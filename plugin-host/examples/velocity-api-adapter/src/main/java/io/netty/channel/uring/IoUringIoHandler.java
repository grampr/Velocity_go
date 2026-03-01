package io.netty.channel.uring;

import io.netty.channel.IoHandlerFactory;

public final class IoUringIoHandler {
  private IoUringIoHandler() {}

  public static IoHandlerFactory newFactory() {
    return NoopIoHandler::new;
  }

  private static final class NoopIoHandler implements io.netty.channel.IoHandler {}
}
