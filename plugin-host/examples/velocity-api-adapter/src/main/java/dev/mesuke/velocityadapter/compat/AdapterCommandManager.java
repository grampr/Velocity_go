package dev.mesuke.velocityadapter.compat;

import com.velocitypowered.api.command.Command;
import com.velocitypowered.api.command.BrigadierCommand;
import com.velocitypowered.api.command.CommandManager;
import com.velocitypowered.api.command.CommandMeta;

import java.util.Arrays;
import java.util.Collection;
import java.util.LinkedHashMap;
import java.util.Map;

public final class AdapterCommandManager implements CommandManager {
  private final Map<String, RegisteredCommand> commands = new LinkedHashMap<>();

  @Override
  public CommandMeta.Builder metaBuilder(String alias) {
    return new SimpleBuilder(alias);
  }

  @Override
  public CommandMeta.Builder metaBuilder(BrigadierCommand command) {
    return new SimpleBuilder(null);
  }

  @Override
  public synchronized void register(CommandMeta meta, Command command) {
    if (meta == null || command == null) {
      return;
    }
    Collection<String> aliases = meta.getAliases();
    for (String alias : aliases) {
      if (alias == null || alias.isBlank()) {
        continue;
      }
      commands.put(alias.toLowerCase(), new RegisteredCommand(meta, command));
    }
  }

  @Override
  public synchronized void unregister(String alias) {
    if (alias == null) {
      return;
    }
    commands.remove(alias.toLowerCase());
  }

  private record RegisteredCommand(CommandMeta meta, Command command) {}

  private static final class SimpleMeta implements CommandMeta {
    private final Collection<String> aliases;

    private SimpleMeta(Collection<String> aliases) {
      this.aliases = aliases;
    }

    @Override
    public Collection<String> getAliases() {
      return aliases;
    }
  }

  private static final class SimpleBuilder implements CommandMeta.Builder {
    private final java.util.LinkedHashSet<String> aliases = new java.util.LinkedHashSet<>();

    private SimpleBuilder(String initialAlias) {
      aliases(initialAlias);
    }

    @Override
    public CommandMeta.Builder aliases(String... inAliases) {
      if (inAliases == null) {
        return this;
      }
      Arrays.stream(inAliases)
          .filter(a -> a != null && !a.isBlank())
          .map(String::trim)
          .forEach(aliases::add);
      return this;
    }

    @Override
    public CommandMeta build() {
      return new SimpleMeta(java.util.List.copyOf(aliases));
    }
  }
}
