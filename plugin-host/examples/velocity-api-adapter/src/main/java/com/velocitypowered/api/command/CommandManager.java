package com.velocitypowered.api.command;

public interface CommandManager {
  CommandMeta.Builder metaBuilder(String alias);
  CommandMeta.Builder metaBuilder(BrigadierCommand command);

  void register(CommandMeta meta, Command command);

  void unregister(String alias);
}
