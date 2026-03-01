package com.velocitypowered.api.event;

import java.util.concurrent.CompletableFuture;

public interface EventManager {
  void register(Object plugin, Object listener);
  <E> void register(Object plugin, Class<E> eventClass, EventHandler<E> handler);
  <E> CompletableFuture<E> fire(E event);
}
