package dev.mesuke.govelocityhost;

import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.List;

final class HostRuntime {
  private final EventDispatcher dispatcher;
  private final JsonFields json;
  private final PluginLoader pluginLoader;

  HostRuntime() {
    this.pluginLoader = new PluginLoader();
    this.dispatcher = new EventDispatcher(loadListeners());
    this.json = new JsonFields();
    log("listeners=" + dispatcher.listenerCount());
    Runtime.getRuntime().addShutdownHook(new Thread(pluginLoader::close));
  }

  void handleLine(String line, PrintWriter out) {
    String type = json.findString(line, "type");
    if (type == null || type.isEmpty()) {
      return;
    }

    switch (type) {
      case "handshake" -> log("received handshake");
      case "event" -> handleEvent(line);
      case "route_decision_request" -> handleRouteDecisionRequest(line, out);
      case "diagnostics_request" -> handleDiagnosticsRequest(line, out);
      default -> log("unknown type=" + type);
    }
  }

  private void handleEvent(String line) {
    String eventName = json.findString(line, "name");
    if (eventName == null || eventName.isEmpty()) {
      return;
    }

    if ("ProxyInitializeEvent".equals(eventName)) {
      dispatcher.onProxyInitialize();
      return;
    }

    if ("ProxyShutdownEvent".equals(eventName)) {
      dispatcher.onProxyShutdown();
      return;
    }

    if ("ConnectionHandshakeEvent".equals(eventName)) {
      ConnectionHandshakeEvent event = new ConnectionHandshakeEvent(
          safe(json.findString(line, "remote_addr")),
          safe(json.findString(line, "listener")),
          json.findInt(line, "protocol_version", 0),
          safe(json.findString(line, "server_address")),
          json.findInt(line, "server_port", 0),
          json.findInt(line, "next_state", 0)
      );
      dispatcher.onConnectionHandshake(event);
      return;
    }

    if ("ListenerBoundEvent".equals(eventName)) {
      ListenerBoundEvent event = new ListenerBoundEvent(
          safe(json.findString(line, "bind")),
          safe(json.findString(line, "listener_type")),
          safe(json.findString(line, "backend"))
      );
      dispatcher.onListenerBound(event);
      return;
    }

    if ("PreLoginEvent".equals(eventName)) {
      PreLoginEvent event = new PreLoginEvent(
          safe(json.findString(line, "remote_addr")),
          safe(json.findString(line, "username"))
      );
      dispatcher.onPreLogin(event);
      return;
    }

    if ("PostLoginEvent".equals(eventName)) {
      PostLoginEvent event = new PostLoginEvent(
          safe(json.findString(line, "remote_addr")),
          safe(json.findString(line, "username"))
      );
      dispatcher.onPostLogin(event);
      return;
    }

    if ("ServerPreConnectEvent".equals(eventName)) {
      ServerPreConnectEvent event = new ServerPreConnectEvent(
          safe(json.findString(line, "remote_addr")),
          safe(json.findString(line, "username")),
          safe(json.findString(line, "server_address")),
          safe(json.findString(line, "default_backend")),
          safe(json.findString(line, "target_backend")),
          safe(json.findString(line, "route_reason"))
      );
      dispatcher.onServerPreConnect(event);
      return;
    }

    if ("DisconnectEvent".equals(eventName)) {
      DisconnectEvent event = new DisconnectEvent(
          safe(json.findString(line, "remote_addr")),
          safe(json.findString(line, "reason"))
      );
      dispatcher.onDisconnect(event);
    }
  }

  private void handleRouteDecisionRequest(String line, PrintWriter out) {
    String requestId = json.findString(line, "request_id");
    if (requestId == null || requestId.isEmpty()) {
      return;
    }

    RouteDecisionRequest req = new RouteDecisionRequest(
        safe(json.findString(line, "remote_addr")),
        safe(json.findString(line, "username")),
        safe(json.findString(line, "server_address")),
        safe(json.findString(line, "default_backend")),
        safe(json.findString(line, "candidate_backend"))
    );

    RouteDecisionResponse resp = dispatcher.decideBackend(req);
    String msg = "{"
        + "\"type\":\"route_decision\","
        + "\"data\":{"
        + "\"request_id\":\"" + JsonFields.escape(requestId) + "\","
        + "\"backend\":\"" + JsonFields.escape(resp.backend()) + "\","
        + "\"reason\":\"" + JsonFields.escape(resp.reason()) + "\""
        + "}"
        + "}";
    out.println(msg);
  }

  private void handleDiagnosticsRequest(String line, PrintWriter out) {
    String requestId = json.findString(line, "request_id");
    if (requestId == null) {
      requestId = "";
    }
    PluginLoader.Diagnostics d = pluginLoader.diagnostics();
    String msg = "{"
        + "\"type\":\"diagnostics_response\","
        + "\"data\":{"
        + "\"request_id\":\"" + JsonFields.escape(requestId) + "\","
        + "\"plugin_dir\":\"" + JsonFields.escape(d.pluginDir()) + "\","
        + "\"lib_dir\":\"" + JsonFields.escape(d.libDir()) + "\","
        + "\"loaded_listeners\":" + toJsonArray(d.loadedListeners()) + ","
        + "\"failed_jars\":" + toJsonArray(d.failedJars()) + ","
        + "\"listener_count\":" + dispatcher.listenerCount()
        + "}"
        + "}";
    out.println(msg);
  }

  private List<HostListener> loadListeners() {
    List<HostListener> listeners = new ArrayList<>();
    listeners.add(new LoggingListener());
    listeners.add(RuleBasedRouteListener.fromEnv("PLUGIN_HOST_ROUTES"));
    listeners.addAll(pluginLoader.loadExternalListeners(System.getenv("PLUGIN_HOST_PLUGIN_DIR")));
    return listeners;
  }

  private static String safe(String value) {
    return value == null ? "" : value;
  }

  static void log(String msg) {
    System.err.println("[plugin-host] " + msg);
  }

  private String toJsonArray(List<String> items) {
    StringBuilder b = new StringBuilder("[");
    for (int i = 0; i < items.size(); i++) {
      if (i > 0) {
        b.append(",");
      }
      b.append("\"").append(JsonFields.escape(items.get(i))).append("\"");
    }
    b.append("]");
    return b.toString();
  }
}
