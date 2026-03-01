package com.velocitypowered.api.event;

@FunctionalInterface
public interface EventHandler<E> {
  void execute(E event);
}
