package com.velocitypowered.api.event.proxy;

import com.velocitypowered.api.network.ListenerType;

public final class ListenerBoundEvent {
  private final ListenerType listenerType;

  public ListenerBoundEvent() {
    this(ListenerType.MINECRAFT);
  }

  public ListenerBoundEvent(ListenerType listenerType) {
    this.listenerType = listenerType;
  }

  public ListenerType getListenerType() {
    return listenerType;
  }
}
