package dev.mesuke.velocityadapter.compat;

import com.velocitypowered.api.event.EventManager;
import com.velocitypowered.api.event.EventHandler;
import com.velocitypowered.api.event.PostOrder;
import com.velocitypowered.api.event.Subscribe;

import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.CompletionStage;

public final class AdapterEventManager implements EventManager {
  private final List<RegisteredHandler> handlers = new ArrayList<>();

  @Override
  public synchronized void register(Object plugin, Object listener) {
    Method[] methods;
    try {
      methods = listener.getClass().getMethods();
    } catch (Throwable t) {
      System.err.println("[velocity-api-adapter] register failed for " + listener.getClass().getName() + ": " + t.getMessage());
      return;
    }
    for (Method m : methods) {
      if (!m.isAnnotationPresent(Subscribe.class)) {
        continue;
      }
      Class<?>[] params = m.getParameterTypes();
      if (params.length != 1) {
        continue;
      }
      Subscribe meta = m.getAnnotation(Subscribe.class);
      handlers.add(new RegisteredHandler(plugin, listener, m, params[0], meta.order()));
    }
    handlers.sort(Comparator.comparingInt(h -> h.order().ordinal()));
  }

  @Override
  public synchronized <E> void register(Object plugin, Class<E> eventClass, EventHandler<E> handler) {
    if (eventClass == null || handler == null) {
      return;
    }
    handlers.add(new RegisteredHandler(plugin, handler, eventClass, PostOrder.NORMAL));
    handlers.sort(Comparator.comparingInt(h -> h.order().ordinal()));
  }

  @Override
  public <E> CompletableFuture<E> fire(E event) {
    List<RegisteredHandler> snapshot;
    synchronized (this) {
      snapshot = new ArrayList<>(handlers);
    }

    List<CompletableFuture<Void>> futures = new ArrayList<>();
    for (RegisteredHandler h : snapshot) {
      if (!h.eventType.isAssignableFrom(event.getClass())) {
        continue;
      }
      futures.add(invokeHandler(h, event));
    }

    if (futures.isEmpty()) {
      return CompletableFuture.completedFuture(event);
    }
    return CompletableFuture.allOf(futures.toArray(new CompletableFuture[0])).thenApply(v -> event);
  }

  private CompletableFuture<Void> invokeHandler(RegisteredHandler handler, Object event) {
    try {
      if (handler.lambdaHandler != null) {
        handler.lambdaHandler.execute(event);
        return CompletableFuture.completedFuture(null);
      }
      Object result = handler.method.invoke(handler.listener, event);
      if (result == null) {
        return CompletableFuture.completedFuture(null);
      }
      if (result instanceof CompletableFuture<?> cf) {
        return cf.thenApply(v -> null);
      }
      if (result instanceof CompletionStage<?> cs) {
        return cs.toCompletableFuture().thenApply(v -> null);
      }
      return CompletableFuture.completedFuture(null);
    } catch (Throwable t) {
      System.err.println("[velocity-api-adapter] event handler error: " + describeError(t));
      t.printStackTrace(System.err);
      return CompletableFuture.completedFuture(null);
    }
  }

  private String describeError(Throwable t) {
    String base = t.getClass().getName() + ": " + t.getMessage();
    Throwable cause = t.getCause();
    int depth = 0;
    while (cause != null && depth < 5) {
      base += " cause[" + depth + "]=" + cause.getClass().getName() + ": " + cause.getMessage();
      cause = cause.getCause();
      depth++;
    }
    return base;
  }

  private static final class RegisteredHandler {
    private final Object plugin;
    private final Object listener;
    private final Method method;
    private final Class<?> eventType;
    private final PostOrder order;
    @SuppressWarnings("rawtypes")
    private final EventHandler lambdaHandler;

    private RegisteredHandler(Object plugin, Object listener, Method method, Class<?> eventType, PostOrder order) {
      this(plugin, listener, method, eventType, order, null);
    }

    @SuppressWarnings("rawtypes")
    private RegisteredHandler(Object plugin, EventHandler handler, Class<?> eventType, PostOrder order) {
      this(plugin, null, null, eventType, order, handler);
    }

    @SuppressWarnings("rawtypes")
    private RegisteredHandler(
        Object plugin,
        Object listener,
        Method method,
        Class<?> eventType,
        PostOrder order,
        EventHandler lambdaHandler
    ) {
      this.plugin = plugin;
      this.listener = listener;
      this.method = method;
      this.eventType = eventType;
      this.order = order;
      this.lambdaHandler = lambdaHandler;
    }

    private PostOrder order() {
      return order;
    }
  }
}
