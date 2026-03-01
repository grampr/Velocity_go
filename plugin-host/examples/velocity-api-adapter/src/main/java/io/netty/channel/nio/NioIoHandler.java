package io.netty.channel.nio;

import io.netty.channel.IoHandlerFactory;

public final class NioIoHandler {
  private NioIoHandler() {}

  public static IoHandlerFactory newFactory() {
    return NoopIoHandler::new;
  }

  private static final class NoopIoHandler implements io.netty.channel.IoHandler {}
}
