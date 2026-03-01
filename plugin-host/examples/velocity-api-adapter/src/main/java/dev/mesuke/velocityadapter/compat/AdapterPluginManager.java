package dev.mesuke.velocityadapter.compat;

import com.velocitypowered.api.plugin.PluginContainer;
import com.velocitypowered.api.plugin.PluginDescription;
import com.velocitypowered.api.plugin.PluginManager;

import java.util.Locale;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentHashMap;

public final class AdapterPluginManager implements PluginManager {
  private final Map<String, PluginContainer> byId = new ConcurrentHashMap<>();

  @Override
  public Optional<PluginContainer> getPlugin(String id) {
    if (id == null) {
      return Optional.empty();
    }
    return Optional.ofNullable(byId.get(id.toLowerCase(Locale.ROOT)));
  }

  public void register(String id, String name, String version, Object instance) {
    if (id == null || id.isBlank()) {
      return;
    }
    String key = id.toLowerCase(Locale.ROOT);
    byId.put(key, new SimpleContainer(new SimpleDescription(id, name, version), instance));
  }

  public MutablePluginContainer createMutableContainer(String id, String name, String version) {
    return new MutablePluginContainer(new SimpleDescription(id, name, version));
  }

  public void registerMutable(MutablePluginContainer container) {
    if (container == null) {
      return;
    }
    String id = container.getDescription().getId();
    if (id == null || id.isBlank()) {
      return;
    }
    byId.put(id.toLowerCase(Locale.ROOT), container);
  }

  private record SimpleDescription(String id, String name, String version) implements PluginDescription {
    @Override
    public String getId() {
      return id;
    }

    @Override
    public Optional<String> getName() {
      return optional(name);
    }

    @Override
    public Optional<String> getVersion() {
      return optional(version);
    }

    private Optional<String> optional(String v) {
      if (v == null || v.isBlank()) {
        return Optional.empty();
      }
      return Optional.of(v);
    }
  }

  private record SimpleContainer(PluginDescription description, Object instance) implements PluginContainer {
    @Override
    public PluginDescription getDescription() {
      return description;
    }

    @Override
    public Optional<?> getInstance() {
      return Optional.ofNullable(instance);
    }
  }

  public static final class MutablePluginContainer implements PluginContainer {
    private final PluginDescription description;
    private volatile Object instance;

    private MutablePluginContainer(PluginDescription description) {
      this.description = description;
    }

    public void setInstance(Object instance) {
      this.instance = instance;
    }

    @Override
    public PluginDescription getDescription() {
      return description;
    }

    @Override
    public Optional<?> getInstance() {
      return Optional.ofNullable(instance);
    }
  }
}
