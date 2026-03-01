package dev.mesuke.velocityadapter.compat;

import com.velocitypowered.api.command.CommandManager;
import com.velocitypowered.api.event.EventManager;
import com.velocitypowered.api.plugin.PluginContainer;
import com.velocitypowered.api.plugin.PluginManager;
import com.velocitypowered.api.proxy.ConsoleCommandSource;
import com.velocitypowered.api.proxy.Player;
import com.velocitypowered.api.proxy.ProxyServer;
import com.velocitypowered.api.util.ProxyVersion;
import dev.mesuke.velocityadapter.api.ProxyServerFacade;
import io.netty.channel.Channel;
import io.netty.channel.ChannelInitializer;
import io.netty.channel.IoEventLoopGroup;
import io.netty.channel.MultiThreadIoEventLoopGroup;
import io.netty.channel.WriteBufferWaterMark;
import io.netty.channel.local.LocalIoHandler;

import java.net.InetSocketAddress;
import java.util.Collection;
import java.util.List;
import java.util.Optional;
import java.util.UUID;
import java.util.function.Supplier;

public final class AdapterProxyServer implements ProxyServer {
  private final ProxyServerFacade facade;
  private final AdapterEventManager eventManager;
  private final AdapterPluginManager pluginManager;
  private final AdapterCommandManager commandManager;
  private final AdapterConsoleCommandSource consoleSource;
  public final ConnectionManagerCompat cm;

  public AdapterProxyServer(
      ProxyServerFacade facade,
      AdapterEventManager eventManager,
      AdapterPluginManager pluginManager
  ) {
    this.facade = facade;
    this.eventManager = eventManager;
    this.pluginManager = pluginManager;
    this.commandManager = new AdapterCommandManager();
    this.consoleSource = new AdapterConsoleCommandSource();
    this.cm = new ConnectionManagerCompat();
  }

  @Override
  public EventManager getEventManager() {
    return eventManager;
  }

  @Override
  public PluginManager getPluginManager() {
    return pluginManager;
  }

  @Override
  public CommandManager getCommandManager() {
    return commandManager;
  }

  @Override
  public ConsoleCommandSource getConsoleCommandSource() {
    return consoleSource;
  }

  @Override
  public ProxyVersion getVersion() {
    return facade.getVersion();
  }

  @Override
  public InetSocketAddress getBoundAddress() {
    return facade.getBoundAddress();
  }

  @Override
  public Optional<PluginContainer> getPlugin(String id) {
    return pluginManager.getPlugin(id);
  }

  @Override
  public Collection<Player> getAllPlayers() {
    return List.of();
  }

  @Override
  public Optional<Player> getPlayer(UUID id) {
    return Optional.empty();
  }

  @Override
  public Optional<Player> getPlayer(String username) {
    return Optional.empty();
  }

  public ProxyServerFacade facade() {
    return facade;
  }

  // Floodgate expects Velocity internals: proxy.cm.serverChannelInitializer / backendChannelInitializer.
  public static final class ConnectionManagerCompat {
    public static final WriteBufferWaterMark SERVER_WRITE_MARK = new WriteBufferWaterMark(1024 * 32, 1024 * 64);
    public final ChannelInitializerRef serverChannelInitializer = new ChannelInitializerRef();
    public final ChannelInitializerRef backendChannelInitializer = new ChannelInitializerRef();
    public final IoEventLoopGroup workerGroup = new MultiThreadIoEventLoopGroup(LocalIoHandler.newFactory());

    public Supplier<ChannelInitializer<Channel>> getServerChannelInitializer() {
      return serverChannelInitializer::get;
    }
  }

  public static final class ChannelInitializerRef {
    private ChannelInitializer<Channel> value = new ChannelInitializer<>() {
      @Override
      protected void initChannel(Channel ch) {
        // no-op
      }
    };

    public ChannelInitializer<Channel> get() {
      return value;
    }

    public void set(ChannelInitializer<Channel> next) {
      if (next != null) {
        value = next;
      }
    }
  }
}
