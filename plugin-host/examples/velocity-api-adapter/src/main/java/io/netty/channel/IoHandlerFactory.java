package io.netty.channel;

@FunctionalInterface
public interface IoHandlerFactory {
  IoHandler create();
}
