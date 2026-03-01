package com.velocitypowered.api.proxy;

import com.velocitypowered.api.command.CommandManager;
import com.velocitypowered.api.event.EventManager;
import com.velocitypowered.api.plugin.PluginContainer;
import com.velocitypowered.api.plugin.PluginManager;
import com.velocitypowered.api.util.ProxyVersion;

import java.net.InetSocketAddress;
import java.util.Collection;
import java.util.Optional;
import java.util.UUID;

public interface ProxyServer {
  EventManager getEventManager();
  PluginManager getPluginManager();
  CommandManager getCommandManager();
  ConsoleCommandSource getConsoleCommandSource();
  ProxyVersion getVersion();
  InetSocketAddress getBoundAddress();
  Optional<PluginContainer> getPlugin(String id);
  Collection<Player> getAllPlayers();
  Optional<Player> getPlayer(UUID id);
  Optional<Player> getPlayer(String username);
}
