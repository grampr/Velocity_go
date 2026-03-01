package dev.mesuke.velocityadapter.api;

import com.velocitypowered.api.util.ProxyVersion;

import java.net.InetSocketAddress;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public final class ProxyServerFacade {
  private final String proxyName;
  private final ProxyVersion version;
  private final InetSocketAddress boundAddress;
  private final List<String> registeredServers;

  public ProxyServerFacade() {
    this.proxyName = envOrDefault("VELOCITY_ADAPTER_PROXY_NAME", "Velocity");
    this.version = new ProxyVersion(
        proxyName,
        envOrDefault("VELOCITY_ADAPTER_PROXY_VERSION", "3.4.0"),
        envOrDefault("VELOCITY_ADAPTER_PROXY_VENDOR", "PaperMC")
    );
    this.boundAddress = new InetSocketAddress(
        envOrDefault("VELOCITY_ADAPTER_BIND_HOST", "0.0.0.0"),
        intEnvOrDefault("VELOCITY_ADAPTER_BIND_PORT", 25577)
    );
    this.registeredServers = parseServers(System.getenv("VELOCITY_ADAPTER_SERVERS"));
  }

  public String getProxyName() {
    return proxyName;
  }

  public List<String> getRegisteredServers() {
    return registeredServers;
  }

  public ProxyVersion getVersion() {
    return version;
  }

  public InetSocketAddress getBoundAddress() {
    return boundAddress;
  }

  public void logInfo(String msg) {
    System.err.println("[velocity-api-adapter] INFO " + msg);
  }

  public void logWarn(String msg) {
    System.err.println("[velocity-api-adapter] WARN " + msg);
  }

  public void logError(String msg) {
    System.err.println("[velocity-api-adapter] ERROR " + msg);
  }

  private static String envOrDefault(String key, String fallback) {
    String value = System.getenv(key);
    if (value == null || value.isBlank()) {
      return fallback;
    }
    return value;
  }

  private static List<String> parseServers(String raw) {
    if (raw == null || raw.isBlank()) {
      return List.of();
    }
    String[] parts = raw.split(",");
    List<String> out = new ArrayList<>();
    for (String part : parts) {
      String v = part.trim();
      if (!v.isEmpty()) {
        out.add(v);
      }
    }
    return Collections.unmodifiableList(out);
  }

  private static int intEnvOrDefault(String key, int fallback) {
    String value = System.getenv(key);
    if (value == null || value.isBlank()) {
      return fallback;
    }
    try {
      return Integer.parseInt(value.trim());
    } catch (NumberFormatException ignored) {
      return fallback;
    }
  }
}
