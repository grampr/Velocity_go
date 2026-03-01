package dev.mesuke.govelocityhost;

import java.io.IOException;
import java.net.URL;
import java.net.URLClassLoader;
import java.nio.file.DirectoryStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import java.util.ServiceLoader;

final class PluginLoader {
  private final List<URLClassLoader> classLoaders = new ArrayList<>();
  private final List<String> loadedListeners = new ArrayList<>();
  private final List<String> failedJars = new ArrayList<>();
  private Path resolvedPluginDir = Paths.get("plugin-host/plugins");
  private Path resolvedLibDir = Paths.get("plugins-libs");
  private List<URL> sharedLibURLs = List.of();

  List<HostListener> loadExternalListeners(String pluginDirRaw) {
    loadedListeners.clear();
    failedJars.clear();
    Path pluginDir = resolvePluginDir(pluginDirRaw);
    resolvedPluginDir = pluginDir;
    resolvedLibDir = resolveLibDir(System.getenv("PLUGIN_HOST_LIB_DIR"));
    sharedLibURLs = collectLibURLs(resolvedLibDir);
    if (!Files.isDirectory(pluginDir)) {
      HostRuntime.log("plugin dir not found: " + pluginDir.toAbsolutePath());
      return List.of();
    }

    List<HostListener> loaded = new ArrayList<>();
    try (DirectoryStream<Path> stream = Files.newDirectoryStream(pluginDir, "*.jar")) {
      for (Path jar : stream) {
        loaded.addAll(loadFromJar(jar));
      }
    } catch (IOException e) {
      HostRuntime.log("failed to scan plugin dir: " + e.getMessage());
    }

    return loaded;
  }

  void close() {
    for (URLClassLoader loader : classLoaders) {
      try {
        loader.close();
      } catch (IOException ignored) {
      }
    }
    classLoaders.clear();
  }

  private List<HostListener> loadFromJar(Path jar) {
    try {
      URLClassLoader loader = new URLClassLoader(
          buildClasspath(jar),
          HostListener.class.getClassLoader()
      );
      classLoaders.add(loader);

      List<HostListener> listeners = new ArrayList<>();
      ServiceLoader<HostListener> services = ServiceLoader.load(HostListener.class, loader);
      for (HostListener listener : services) {
        listeners.add(listener);
        loadedListeners.add(listener.getClass().getName() + "@" + jar.getFileName());
        HostRuntime.log("loaded external listener=" + listener.getClass().getName()
            + " from " + jar.getFileName());
      }
      return listeners;
    } catch (Throwable e) {
      failedJars.add(jar.getFileName() + ": " + e.getMessage());
      HostRuntime.log("failed to load plugin jar=" + jar.getFileName() + " err=" + e.getMessage());
      return List.of();
    }
  }

  Diagnostics diagnostics() {
    return new Diagnostics(
        resolvedPluginDir.toAbsolutePath().toString(),
        resolvedLibDir.toAbsolutePath().toString(),
        List.copyOf(loadedListeners),
        List.copyOf(failedJars)
    );
  }

  private static Path resolvePluginDir(String pluginDirRaw) {
    String path = pluginDirRaw;
    if (path == null || path.isBlank()) {
      path = "plugin-host/plugins";
    }
    return Paths.get(path);
  }

  private static Path resolveLibDir(String libDirRaw) {
    String path = libDirRaw;
    if (path == null || path.isBlank()) {
      path = "plugins-libs";
    }
    return Paths.get(path);
  }

  private static List<URL> collectLibURLs(Path libDir) {
    if (!Files.isDirectory(libDir)) {
      return List.of();
    }
    List<URL> urls = new ArrayList<>();
    try (DirectoryStream<Path> stream = Files.newDirectoryStream(libDir, "*.jar")) {
      for (Path jar : stream) {
        urls.add(jar.toUri().toURL());
      }
    } catch (Exception e) {
      HostRuntime.log("failed to scan lib dir=" + libDir + " err=" + e.getMessage());
    }
    return urls;
  }

  private URL[] buildClasspath(Path pluginJar) throws Exception {
    List<URL> urls = new ArrayList<>(1 + sharedLibURLs.size());
    urls.add(pluginJar.toUri().toURL());
    urls.addAll(sharedLibURLs);
    return urls.toArray(new URL[0]);
  }

  record Diagnostics(
      String pluginDir,
      String libDir,
      List<String> loadedListeners,
      List<String> failedJars
  ) {}
}
