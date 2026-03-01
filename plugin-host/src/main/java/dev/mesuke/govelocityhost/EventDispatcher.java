package dev.mesuke.govelocityhost;

import java.util.List;

final class EventDispatcher {
  private final List<HostListener> listeners;

  EventDispatcher(List<HostListener> listeners) {
    this.listeners = listeners;
  }

  int listenerCount() {
    return listeners.size();
  }

  void onProxyInitialize() {
    for (HostListener listener : listeners) {
      listener.onProxyInitialize();
    }
  }

  void onProxyShutdown() {
    for (HostListener listener : listeners) {
      listener.onProxyShutdown();
    }
  }

  void onConnectionHandshake(ConnectionHandshakeEvent event) {
    for (HostListener listener : listeners) {
      listener.onConnectionHandshake(event);
    }
  }

  void onListenerBound(ListenerBoundEvent event) {
    for (HostListener listener : listeners) {
      listener.onListenerBound(event);
    }
  }

  void onPreLogin(PreLoginEvent event) {
    for (HostListener listener : listeners) {
      listener.onPreLogin(event);
    }
  }

  void onPostLogin(PostLoginEvent event) {
    for (HostListener listener : listeners) {
      listener.onPostLogin(event);
    }
  }

  void onServerPreConnect(ServerPreConnectEvent event) {
    for (HostListener listener : listeners) {
      listener.onServerPreConnect(event);
    }
  }

  void onDisconnect(DisconnectEvent event) {
    for (HostListener listener : listeners) {
      listener.onDisconnect(event);
    }
  }

  RouteDecisionResponse decideBackend(RouteDecisionRequest req) {
    RouteDecisionResponse latest = RouteDecisionResponse.noDecision();
    for (HostListener listener : listeners) {
      RouteDecisionResponse response = listener.decideBackend(req);
      if (response != null && response.hasDecision()) {
        latest = response;
      }
    }

    if (latest.hasDecision()) {
      return latest;
    }

    if (!req.candidateBackend().isEmpty()) {
      return new RouteDecisionResponse(req.candidateBackend(), "plugin-host keep candidate");
    }
    if (!req.defaultBackend().isEmpty()) {
      return new RouteDecisionResponse(req.defaultBackend(), "plugin-host fallback default");
    }
    return RouteDecisionResponse.noDecision();
  }
}
