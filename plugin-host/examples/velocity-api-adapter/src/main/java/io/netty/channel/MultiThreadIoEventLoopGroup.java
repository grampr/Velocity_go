package io.netty.channel;

import io.netty.channel.nio.NioEventLoopGroup;

public class MultiThreadIoEventLoopGroup extends NioEventLoopGroup implements IoEventLoopGroup {
  public MultiThreadIoEventLoopGroup(IoHandlerFactory ignoredFactory) {
    super(0);
  }
}
