package dev.mesuke.velocityadapter;

import dev.mesuke.govelocityhost.HostListener;
import dev.mesuke.govelocityhost.ListenerBoundEvent;
import dev.mesuke.govelocityhost.PostLoginEvent;
import dev.mesuke.govelocityhost.PreLoginEvent;
import dev.mesuke.govelocityhost.RouteDecisionRequest;
import dev.mesuke.govelocityhost.RouteDecisionResponse;
import dev.mesuke.govelocityhost.ServerPreConnectEvent;
import dev.mesuke.velocityadapter.api.LoginContext;
import dev.mesuke.velocityadapter.api.ProxyServerFacade;
import dev.mesuke.velocityadapter.api.ServerPreConnectContext;
import dev.mesuke.velocityadapter.api.VelocityPluginLike;
import dev.mesuke.velocityadapter.compat.AdapterEventManager;
import dev.mesuke.velocityadapter.compat.AdapterInjector;
import dev.mesuke.velocityadapter.compat.AdapterPluginManager;
import dev.mesuke.velocityadapter.compat.AdapterProxyServer;

import com.velocitypowered.api.proxy.ProxyServer;
import com.velocitypowered.api.proxy.Player;
import com.velocitypowered.api.plugin.Plugin;
import com.velocitypowered.api.plugin.PluginContainer;
import com.velocitypowered.api.plugin.annotation.DataDirectory;

import com.google.inject.Injector;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.File;
import java.io.InputStream;
import java.lang.reflect.Constructor;
import java.lang.reflect.Method;
import java.lang.reflect.Parameter;
import java.net.URL;
import java.net.URLClassLoader;
import java.nio.charset.StandardCharsets;
import java.nio.file.DirectoryStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Optional;
import java.util.UUID;
import java.util.concurrent.CompletableFuture;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Compatibility adapter with facade API:
 * - discovers jars with velocity-plugin.json
 * - loads main class
 * - supports typed plugin API (VelocityPluginLike)
 * - keeps legacy reflection fallback
 */
public final class VelocityApiAdapterListener implements HostListener {
  private static final String MANIFEST = "velocity-plugin.json";

  private final ProxyServerFacade proxy;
  private final AdapterEventManager eventManager;
  private final AdapterPluginManager pluginManager;
  private final AdapterProxyServer compatProxy;
  private final List<LoadedPlugin> plugins;

  public VelocityApiAdapterListener() {
    this.proxy = new ProxyServerFacade();
    this.eventManager = new AdapterEventManager();
    this.pluginManager = new AdapterPluginManager();
    this.compatProxy = new AdapterProxyServer(proxy, eventManager, pluginManager);
    this.plugins = discoverPlugins();
    for (LoadedPlugin plugin : this.plugins) {
      try {
        activatePlugin(plugin);
      } catch (Throwable t) {
        System.err.println("[velocity-api-adapter] activation failed id=" + plugin.id() + " err=" + t.getMessage());
      }
    }
    System.err.println("[velocity-api-adapter] loaded plugins=" + plugins.size());
  }

  @Override
  public void onProxyInitialize() {
    com.velocitypowered.api.event.proxy.ProxyInitializeEvent event =
        new com.velocitypowered.api.event.proxy.ProxyInitializeEvent();
    await(eventManager.fire(event));
  }

  @Override
  public void onProxyShutdown() {
    com.velocitypowered.api.event.proxy.ProxyShutdownEvent event =
        new com.velocitypowered.api.event.proxy.ProxyShutdownEvent();
    await(eventManager.fire(event));
  }

  @Override
  public void onListenerBound(ListenerBoundEvent event) {
    com.velocitypowered.api.network.ListenerType type = parseListenerType(event.listenerType());
    com.velocitypowered.api.event.proxy.ListenerBoundEvent compatEvent =
        new com.velocitypowered.api.event.proxy.ListenerBoundEvent(type);
    await(eventManager.fire(compatEvent));
    verifyGeyserDirectConnection();
  }

  @Override
  public void onPreLogin(PreLoginEvent event) {
    com.velocitypowered.api.event.connection.PreLoginEvent compatEvent =
        new com.velocitypowered.api.event.connection.PreLoginEvent(event.username(), event.remoteAddr());
    await(eventManager.fire(compatEvent));

    LoginContext context = new LoginContext(event.remoteAddr(), event.username());
    for (LoadedPlugin plugin : plugins) {
      plugin.onPreLogin(event, context);
    }
  }

  @Override
  public void onPostLogin(PostLoginEvent event) {
    Player player = new SyntheticPlayer(event.username());
    com.velocitypowered.api.event.connection.PostLoginEvent compatEvent =
        new com.velocitypowered.api.event.connection.PostLoginEvent(player);
    await(eventManager.fire(compatEvent));
  }

  @Override
  public void onServerPreConnect(ServerPreConnectEvent event) {
    com.velocitypowered.api.event.player.ServerPreConnectEvent compatEvent =
        new com.velocitypowered.api.event.player.ServerPreConnectEvent(
            event.username(),
            event.serverAddress(),
            event.defaultBackend(),
            event.targetBackend()
        );
    await(eventManager.fire(compatEvent));

    ServerPreConnectContext context = new ServerPreConnectContext(
        event.remoteAddr(),
        event.username(),
        event.serverAddress(),
        event.defaultBackend(),
        compatEvent.getTargetBackend(),
        event.routeReason()
    );
    for (LoadedPlugin plugin : plugins) {
      plugin.onServerPreConnect(event, context);
    }
  }

  @Override
  public RouteDecisionResponse decideBackend(RouteDecisionRequest req) {
    com.velocitypowered.api.event.player.ServerPreConnectEvent compatEvent =
        new com.velocitypowered.api.event.player.ServerPreConnectEvent(
            req.username(),
            req.serverAddress(),
            req.defaultBackend(),
            req.candidateBackend()
        );
    await(eventManager.fire(compatEvent));
    if (compatEvent.getTargetBackend() != null
        && !compatEvent.getTargetBackend().isBlank()
        && !compatEvent.getTargetBackend().equals(req.candidateBackend())) {
      return new RouteDecisionResponse(compatEvent.getTargetBackend(), "velocity-api-compat @Subscribe override");
    }

    ServerPreConnectContext context = new ServerPreConnectContext(
        req.remoteAddr(),
        req.username(),
        req.serverAddress(),
        req.defaultBackend(),
        req.candidateBackend(),
        "candidate"
    );

    for (LoadedPlugin plugin : plugins) {
      Optional<String> legacyDecision = plugin.decideBackendLegacy(req);
      if (legacyDecision.isPresent()) {
        return new RouteDecisionResponse(legacyDecision.get(), "velocity-api-adapter plugin=" + plugin.id());
      }

      plugin.onServerPreConnect(null, context);
      if (context.targetBackend() != null && !context.targetBackend().isBlank()
          && !context.targetBackend().equals(req.candidateBackend())) {
        String reason = context.routeReason();
        if (reason == null || reason.isBlank()) {
          reason = "velocity-api-adapter plugin=" + plugin.id();
        }
        return new RouteDecisionResponse(context.targetBackend(), reason);
      }
    }

    return RouteDecisionResponse.noDecision();
  }

  private List<LoadedPlugin> discoverPlugins() {
    DuplicatePolicy duplicatePolicy = DuplicatePolicy.fromEnv(System.getenv("VELOCITY_ADAPTER_DUPLICATE_ID"));
    boolean failFastOnDuplicateReject = boolEnv(System.getenv("VELOCITY_ADAPTER_DUPLICATE_FAIL_FAST"));
    String pluginDirRaw = System.getenv("VELOCITY_PLUGIN_DIR");
    Path pluginDir = Paths.get(pluginDirRaw == null || pluginDirRaw.isBlank() ? "plugins" : pluginDirRaw);
    String libDirRaw = System.getenv("VELOCITY_PLUGIN_LIB_DIR");
    Path libDir = Paths.get(libDirRaw == null || libDirRaw.isBlank() ? "plugins-libs" : libDirRaw);
    List<URL> pluginLibURLs = collectLibURLs(libDir);
    if (!pluginLibURLs.isEmpty()) {
      System.err.println("[velocity-api-adapter] plugin shared libs loaded from " + libDir.toAbsolutePath()
          + " count=" + pluginLibURLs.size());
    }
    if (!Files.isDirectory(pluginDir)) {
      System.err.println("[velocity-api-adapter] velocity plugin dir not found: " + pluginDir.toAbsolutePath());
      return List.of();
    }

    List<LoadedPlugin> result = new ArrayList<>();
    Map<String, Integer> byID = new HashMap<>();
    try (DirectoryStream<Path> stream = Files.newDirectoryStream(pluginDir, "*.jar")) {
      for (Path jar : stream) {
        Optional<LoadedPlugin> loaded = loadPlugin(jar, pluginLibURLs);
        if (loaded.isEmpty()) {
          continue;
        }
        LoadedPlugin plugin = loaded.get();
        String id = plugin.id();
        Integer existingIndex = byID.get(id);
        if (existingIndex == null) {
          byID.put(id, result.size());
          result.add(plugin);
          continue;
        }

        switch (duplicatePolicy) {
          case FIRST -> {
            System.err.println("[velocity-api-adapter] duplicate plugin id ignored"
                + " id=" + id
                + " new_main=" + plugin.metadata.mainClass()
                + " kept_main=" + result.get(existingIndex).metadata.mainClass());
          }
          case LAST -> {
            System.err.println("[velocity-api-adapter] duplicate plugin id replaced"
                + " id=" + id
                + " old_main=" + result.get(existingIndex).metadata.mainClass()
                + " new_main=" + plugin.metadata.mainClass());
            result.set(existingIndex, plugin);
          }
          case REJECT -> {
            String message = "[velocity-api-adapter] duplicate plugin id rejected"
                + " id=" + id
                + " main=" + plugin.metadata.mainClass();
            System.err.println(message);
            if (failFastOnDuplicateReject) {
              throw new IllegalStateException(message);
            }
          }
        }
      }
    } catch (Exception e) {
      System.err.println("[velocity-api-adapter] scan failed: " + e.getMessage());
      if (failFastOnDuplicateReject) {
        throw new IllegalStateException("velocity-api-adapter startup aborted: " + e.getMessage(), e);
      }
    }
    return result;
  }

  private Optional<LoadedPlugin> loadPlugin(Path jarPath, List<URL> pluginLibURLs) {
    try {
      URL[] cp = buildPluginClasspath(jarPath, pluginLibURLs);
      URLClassLoader loader = new URLClassLoader(cp, getClass().getClassLoader());
      String manifest = readManifest(loader);
      if (manifest == null) {
        loader.close();
        return Optional.empty();
      }

      String id = findManifestField(manifest, "id").orElse(jarPath.getFileName().toString());
      String manifestName = findManifestField(manifest, "name").orElse(id);
      String manifestVersion = findManifestField(manifest, "version").orElse("unknown");
      String mainClass = findManifestField(manifest, "main").orElse(null);
      if (mainClass == null || mainClass.isBlank()) {
        loader.close();
        return Optional.empty();
      }

      Class<?> clazz = loader.loadClass(mainClass);
      PluginMetadata metadata = resolveMetadata(clazz, id, manifestName, manifestVersion, mainClass);
      AdapterPluginManager.MutablePluginContainer container =
          pluginManager.createMutableContainer(metadata.id(), metadata.name(), metadata.version());
      Object instance = instantiate(clazz, metadata, container, proxy, compatProxy);
      LoadedPlugin plugin = new LoadedPlugin(metadata, loader, instance);
      container.setInstance(instance);
      pluginManager.registerMutable(container);
      return Optional.of(plugin);
    } catch (Throwable t) {
      String err = t.getClass().getName() + ": " + t.getMessage();
      Throwable cause = t.getCause();
      if (cause != null) {
        err += " cause=" + cause.getClass().getName() + ": " + cause.getMessage();
      }
      System.err.println("[velocity-api-adapter] failed to load " + jarPath.getFileName() + " err=" + err);
      return Optional.empty();
    }
  }

  private URL[] buildPluginClasspath(Path pluginJar, List<URL> pluginLibURLs) throws Exception {
    List<URL> urls = new ArrayList<>(1 + pluginLibURLs.size());
    urls.add(pluginJar.toUri().toURL());
    urls.addAll(pluginLibURLs);
    return urls.toArray(new URL[0]);
  }

  private List<URL> collectLibURLs(Path libDir) {
    if (!Files.isDirectory(libDir)) {
      return List.of();
    }
    List<URL> urls = new ArrayList<>();
    try (DirectoryStream<Path> stream = Files.newDirectoryStream(libDir, "*.jar")) {
      for (Path jar : stream) {
        urls.add(jar.toUri().toURL());
      }
    } catch (Exception e) {
      System.err.println("[velocity-api-adapter] failed to scan VELOCITY_PLUGIN_LIB_DIR: " + e.getMessage());
    }
    return urls;
  }

  private Object instantiate(
      Class<?> clazz,
      PluginMetadata metadata,
      PluginContainer container,
      ProxyServerFacade proxy,
      ProxyServer compatProxy
  ) throws Exception {
    Path dataDir = Paths.get("plugins-data", metadata.id());
    Files.createDirectories(dataDir);

    Logger logger = LoggerFactory.getLogger(clazz);
    AdapterInjector injector = new AdapterInjector(
        compatProxy,
        proxy,
        container,
        dataDir,
        dataDir.toFile(),
        logger
    );

    Constructor<?>[] constructors = clazz.getDeclaredConstructors();
    java.util.Arrays.sort(constructors, (a, b) -> Integer.compare(b.getParameterCount(), a.getParameterCount()));
    for (Constructor<?> ctor : constructors) {
      Object[] args = resolveConstructorArgs(ctor, compatProxy, proxy, container, dataDir, logger, injector);
      if (args == null) {
        continue;
      }
      ctor.setAccessible(true);
      return ctor.newInstance(args);
    }
    throw new IllegalStateException("no compatible constructor for " + clazz.getName());
  }

  private Object[] resolveConstructorArgs(
      Constructor<?> ctor,
      ProxyServer compatProxy,
      ProxyServerFacade proxy,
      PluginContainer container,
      Path dataDir,
      Logger logger,
      Injector injector
  ) {
    Parameter[] params = ctor.getParameters();
    Object[] args = new Object[params.length];
    for (int i = 0; i < params.length; i++) {
      Parameter p = params[i];
      Class<?> t = p.getType();
      Object value = resolveDirectParam(t, compatProxy, proxy, container, dataDir, logger, injector);
      if (value == null && p.isAnnotationPresent(DataDirectory.class)) {
        if (Path.class.isAssignableFrom(t)) {
          value = dataDir;
        } else if (File.class.isAssignableFrom(t)) {
          value = dataDir.toFile();
        }
      }
      if (value == null) {
        return null;
      }
      args[i] = value;
    }
    return args;
  }

  private Object resolveDirectParam(
      Class<?> t,
      ProxyServer compatProxy,
      ProxyServerFacade proxy,
      PluginContainer container,
      Path dataDir,
      Logger logger,
      Injector injector
  ) {
    if (t.isAssignableFrom(compatProxy.getClass())) {
      return compatProxy;
    }
    if (t.isAssignableFrom(proxy.getClass())) {
      return proxy;
    }
    if (PluginContainer.class.isAssignableFrom(t)) {
      return container;
    }
    if (Injector.class.isAssignableFrom(t)) {
      return injector;
    }
    if (Logger.class.isAssignableFrom(t)) {
      return logger;
    }
    if (Path.class.isAssignableFrom(t)) {
      return dataDir;
    }
    if (File.class.isAssignableFrom(t)) {
      return dataDir.toFile();
    }
    return null;
  }

  private PluginMetadata resolveMetadata(
      Class<?> clazz,
      String fallbackID,
      String fallbackName,
      String fallbackVersion,
      String mainClass
  ) {
    Plugin pluginMeta = clazz.getAnnotation(Plugin.class);
    if (pluginMeta == null) {
      return new PluginMetadata(fallbackID, fallbackName, fallbackVersion, mainClass, "manifest");
    }

    String id = coalesce(pluginMeta.id(), fallbackID);
    String name = coalesce(pluginMeta.name(), fallbackName);
    String version = coalesce(pluginMeta.version(), fallbackVersion);
    return new PluginMetadata(id, name, version, mainClass, "annotation+manifest");
  }

  private String coalesce(String primary, String fallback) {
    if (primary == null || primary.isBlank()) {
      return fallback;
    }
    return primary;
  }

  private boolean boolEnv(String raw) {
    if (raw == null || raw.isBlank()) {
      return false;
    }
    String normalized = raw.trim().toLowerCase(Locale.ROOT);
    return normalized.equals("1")
        || normalized.equals("true")
        || normalized.equals("yes")
        || normalized.equals("on");
  }

  private com.velocitypowered.api.network.ListenerType parseListenerType(String raw) {
    if (raw == null || raw.isBlank()) {
      return com.velocitypowered.api.network.ListenerType.MINECRAFT;
    }
    try {
      return com.velocitypowered.api.network.ListenerType.valueOf(raw.trim().toUpperCase(Locale.ROOT));
    } catch (IllegalArgumentException ignored) {
      return com.velocitypowered.api.network.ListenerType.MINECRAFT;
    }
  }

  private void await(CompletableFuture<?> future) {
    try {
      future.join();
    } catch (Throwable t) {
      System.err.println("[velocity-api-adapter] async handler error: " + t.getMessage());
    }
  }

  private void activatePlugin(LoadedPlugin plugin) {
    plugin.onProxyInitialize(proxy);
    plugin.autoRegister(eventManager);
    PluginMetadata metadata = plugin.metadata;
    System.err.println("[velocity-api-adapter] loaded"
        + " id=" + metadata.id()
        + " name=" + metadata.name()
        + " version=" + metadata.version()
        + " main=" + metadata.mainClass()
        + " source=" + metadata.source());
  }

  private String readManifest(ClassLoader loader) {
    try (InputStream in = loader.getResourceAsStream(MANIFEST)) {
      if (in == null) {
        return null;
      }
      return new String(in.readAllBytes(), StandardCharsets.UTF_8);
    } catch (Exception e) {
      return null;
    }
  }

  private Optional<String> findManifestField(String json, String key) {
    Pattern p = Pattern.compile("\\\"" + Pattern.quote(key) + "\\\"\\s*:\\s*\\\"((?:\\\\.|[^\\\\\\\"])*)\\\"");
    Matcher m = p.matcher(json);
    if (!m.find()) {
      return Optional.empty();
    }
    return Optional.of(unescape(m.group(1)));
  }

  private String unescape(String value) {
    StringBuilder out = new StringBuilder(value.length());
    boolean esc = false;
    for (int i = 0; i < value.length(); i++) {
      char ch = value.charAt(i);
      if (esc) {
        switch (ch) {
          case '"' -> out.append('"');
          case '\\' -> out.append('\\');
          case '/' -> out.append('/');
          case 'b' -> out.append('\b');
          case 'f' -> out.append('\f');
          case 'n' -> out.append('\n');
          case 'r' -> out.append('\r');
          case 't' -> out.append('\t');
          case 'u' -> out.append('u');
          default -> out.append(ch);
        }
        esc = false;
      } else if (ch == '\\') {
        esc = true;
      } else {
        out.append(ch);
      }
    }
    if (esc) {
      out.append('\\');
    }
    return out.toString();
  }

  private void verifyGeyserDirectConnection() {
    for (LoadedPlugin plugin : plugins) {
      if (!"geyser".equalsIgnoreCase(plugin.id())) {
        continue;
      }
      try {
        Object instance = plugin.instance;
        if (instance == null) {
          continue;
        }
        Class<?> clazz = instance.getClass();
        if (!"org.geysermc.geyser.platform.velocity.GeyserVelocityPlugin".equals(clazz.getName())) {
          continue;
        }
        var injectorField = clazz.getDeclaredField("geyserInjector");
        injectorField.setAccessible(true);
        Object injector = injectorField.get(instance);
        if (injector == null) {
          System.err.println("[velocity-api-adapter] geyser direct-connection injector=null");
          return;
        }
        var localChannelField = injector.getClass().getSuperclass().getDeclaredField("localChannel");
        localChannelField.setAccessible(true);
        Object localChannel = localChannelField.get(injector);
        if (localChannel == null) {
          System.err.println("[velocity-api-adapter] geyser direct-connection localChannel=null");
          return;
        }
        System.err.println("[velocity-api-adapter] geyser direct-connection localChannel initialized");
      } catch (Throwable t) {
        System.err.println("[velocity-api-adapter] geyser direct-connection probe failed: " + t.getMessage());
      }
      return;
    }
  }

  private static final class LoadedPlugin {
    private final PluginMetadata metadata;
    @SuppressWarnings("unused")
    private final URLClassLoader classLoader;
    private final Object instance;
    private final VelocityPluginLike typed;

    private LoadedPlugin(PluginMetadata metadata, URLClassLoader classLoader, Object instance) {
      this.metadata = metadata;
      this.classLoader = classLoader;
      this.instance = instance;
      this.typed = instance instanceof VelocityPluginLike v ? v : null;
    }

    private void onProxyInitialize(ProxyServerFacade proxy) {
      if (typed != null) {
        typed.onProxyInitialize(proxy);
        return;
      }
      invokeVoid("onProxyInitialize", ProxyServerFacade.class, proxy);
    }

    private void onPreLogin(PreLoginEvent hostEvent, LoginContext context) {
      if (typed != null) {
        typed.onPreLogin(context);
        return;
      }
      invokeVoid("onPreLogin", LoginContext.class, context);
      invokeVoid("onPreLogin", PreLoginEvent.class, hostEvent);
    }

    private void onServerPreConnect(ServerPreConnectEvent hostEvent, ServerPreConnectContext context) {
      if (typed != null) {
        typed.onServerPreConnect(context);
        return;
      }
      invokeVoid("onServerPreConnect", ServerPreConnectContext.class, context);
      if (hostEvent != null) {
        invokeVoid("onServerPreConnect", ServerPreConnectEvent.class, hostEvent);
      }
    }

    private Optional<String> decideBackendLegacy(RouteDecisionRequest req) {
      return invokeString("decideBackend", RouteDecisionRequest.class, req);
    }

    private String id() {
      return metadata.id();
    }

    private void autoRegister(AdapterEventManager eventManager) {
      try {
        eventManager.register(instance, instance);
      } catch (Throwable t) {
        System.err.println("[velocity-api-adapter] plugin=" + metadata.id() + " auto-register failed: " + t.getMessage());
      }
    }

    private void invokeVoid(String methodName, Class<?> argType, Object arg) {
      try {
        Method m = instance.getClass().getMethod(methodName, argType);
        m.invoke(instance, arg);
      } catch (NoSuchMethodException ignored) {
      } catch (Throwable t) {
        System.err.println("[velocity-api-adapter] plugin=" + metadata.id() + " method=" + methodName + " err=" + t.getMessage());
      }
    }

    private Optional<String> invokeString(String methodName, Class<?> argType, Object arg) {
      try {
        Method m = instance.getClass().getMethod(methodName, argType);
        Object result = m.invoke(instance, arg);
        if (result instanceof String s && !s.isBlank()) {
          return Optional.of(s);
        }
      } catch (NoSuchMethodException ignored) {
      } catch (Throwable t) {
        System.err.println("[velocity-api-adapter] plugin=" + metadata.id() + " method=" + methodName + " err=" + t.getMessage());
      }
      return Optional.empty();
    }
  }

  private enum DuplicatePolicy {
    FIRST,
    LAST,
    REJECT;

    static DuplicatePolicy fromEnv(String value) {
      if (value == null || value.isBlank()) {
        return FIRST;
      }
      return switch (value.trim().toLowerCase(Locale.ROOT)) {
        case "first", "keep-first" -> FIRST;
        case "last", "keep-last", "replace" -> LAST;
        case "reject", "error" -> REJECT;
        default -> FIRST;
      };
    }
  }

  private static final class SyntheticPlayer implements Player {
    private final String username;
    private final UUID uniqueID;

    private SyntheticPlayer(String username) {
      this.username = username == null ? "" : username;
      this.uniqueID = UUID.nameUUIDFromBytes(("velocity-go:" + this.username).getBytes(StandardCharsets.UTF_8));
    }

    @Override
    public String getUsername() {
      return username;
    }

    @Override
    public UUID getUniqueId() {
      return uniqueID;
    }
  }

  private record PluginMetadata(
      String id,
      String name,
      String version,
      String mainClass,
      String source
  ) {}
}
