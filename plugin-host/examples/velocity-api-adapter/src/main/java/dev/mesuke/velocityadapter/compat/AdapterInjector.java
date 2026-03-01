package dev.mesuke.velocityadapter.compat;

import com.google.inject.Injector;
import com.google.inject.Module;
import com.google.inject.Singleton;

import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

public final class AdapterInjector implements Injector {
  private final Map<Class<?>, Object> known = new LinkedHashMap<>();
  private final List<ProviderMethod> providers = new ArrayList<>();

  public AdapterInjector(Object... values) {
    remember(this);
    if (values == null) {
      return;
    }
    for (Object value : values) {
      remember(value);
    }
  }

  @Override
  @SuppressWarnings("unchecked")
  public <T> T getInstance(Class<T> type) {
    return getInstance(type, new HashSet<>());
  }

  @SuppressWarnings("unchecked")
  private <T> T getInstance(Class<T> type, Set<Class<?>> resolving) {
    if (type == null) {
      return null;
    }
    Object knownValue = findKnown(type);
    if (knownValue != null) {
      return (T) knownValue;
    }
    if (resolving.contains(type)) {
      if (type.isInterface()) {
        return (T) Proxy.newProxyInstance(
            type.getClassLoader(),
            new Class<?>[]{type},
            (obj, method, args) -> defaultValue(method.getReturnType())
        );
      }
      return null;
    }
    resolving.add(type);

    Object providedValue = resolveFromProviders(type, resolving);
    if (providedValue != null) {
      resolving.remove(type);
      return (T) providedValue;
    }

    try {
      Constructor<?> ctor = selectConstructor(type);
      Object[] args = resolveArgs(ctor.getParameterTypes(), resolving);
      ctor.setAccessible(true);
      Object instance = ctor.newInstance(args);
      injectMembers(instance, resolving);
      if (isSingleton(type)) {
        known.put(type, instance);
      }
      resolving.remove(type);
      return (T) instance;
    } catch (Exception e) {
      resolving.remove(type);
      if (type.isInterface()) {
        Object proxy = Proxy.newProxyInstance(
            type.getClassLoader(),
            new Class<?>[]{type},
            (obj, method, args) -> defaultValue(method.getReturnType())
        );
        return (T) proxy;
      }
      throw new RuntimeException("cannot instantiate " + type.getName(), e);
    }
  }

  @Override
  public Injector createChildInjector(Module... modules) {
    AdapterInjector child = new AdapterInjector();
    for (Object instance : known.values()) {
      child.remember(instance);
    }
    for (ProviderMethod provider : providers) {
      child.providers.add(provider);
    }
    child.applyModules(filterModules(modules));
    return child;
  }

  private static List<Module> filterModules(Module... modules) {
    List<Module> copiedModules = new ArrayList<>();
    if (modules == null) {
      return copiedModules;
    }
    for (Module module : modules) {
      if (module != null) {
        copiedModules.add(module);
      }
    }
    return copiedModules;
  }

  private Object findKnown(Class<?> type) {
    Object direct = known.get(type);
    if (direct != null) {
      return direct;
    }
    for (Object value : known.values()) {
      if (value != null && type.isAssignableFrom(value.getClass())) {
        return value;
      }
    }
    return null;
  }

  private Constructor<?> selectConstructor(Class<?> type) throws NoSuchMethodException {
    Constructor<?>[] constructors = type.getDeclaredConstructors();
    for (Constructor<?> constructor : constructors) {
      if (hasInjectAnnotation(constructor.getAnnotations())) {
        return constructor;
      }
    }
    try {
      return type.getDeclaredConstructor();
    } catch (NoSuchMethodException ignored) {
      if (constructors.length == 0) {
        throw ignored;
      }
      return constructors[0];
    }
  }

  private Object[] resolveArgs(Class<?>[] parameterTypes, Set<Class<?>> resolving) {
    Object[] args = new Object[parameterTypes.length];
    for (int i = 0; i < parameterTypes.length; i++) {
      args[i] = getInstance(parameterTypes[i], resolving);
    }
    return args;
  }

  private void injectMembers(Object instance, Set<Class<?>> resolving) {
    Class<?> current = instance.getClass();
    while (current != null && current != Object.class) {
      for (Field field : current.getDeclaredFields()) {
        if (!hasInjectAnnotation(field.getAnnotations())) {
          continue;
        }
        try {
          field.setAccessible(true);
          field.set(instance, getInstance(field.getType(), resolving));
        } catch (Exception ignored) {
          // best effort compatibility
        }
      }
      for (Method method : current.getDeclaredMethods()) {
        if (!hasInjectAnnotation(method.getAnnotations())) {
          continue;
        }
        try {
          method.setAccessible(true);
          method.invoke(instance, resolveArgs(method.getParameterTypes(), resolving));
        } catch (Exception ignored) {
          // best effort compatibility
        }
      }
      current = current.getSuperclass();
    }
  }

  private void applyModules(List<Module> modules) {
    for (Module module : modules) {
      remember(module);
      for (Method method : module.getClass().getDeclaredMethods()) {
        if (!hasProvidesAnnotation(method.getAnnotations())) {
          continue;
        }
        method.setAccessible(true);
        providers.add(new ProviderMethod(module, method));
      }
    }
  }

  private Object resolveFromProviders(Class<?> wanted, Set<Class<?>> resolving) {
    for (ProviderMethod provider : providers) {
      Class<?> returnType = provider.method.getReturnType();
      if (!wanted.isAssignableFrom(returnType) && !returnType.isAssignableFrom(wanted)) {
        continue;
      }
      try {
        Object[] args = resolveArgs(provider.method.getParameterTypes(), resolving);
        Object value = provider.method.invoke(provider.module, args);
        if (value == null) {
          continue;
        }
        rememberWithType(returnType, value);
        rememberWithType(value.getClass(), value);
        return value;
      } catch (Exception ignored) {
        // best effort compatibility
      }
    }
    return null;
  }

  private void remember(Object value) {
    if (value == null) {
      return;
    }
    rememberWithType(value.getClass(), value);
  }

  private void rememberWithType(Class<?> type, Object value) {
    if (type == null || value == null) {
      return;
    }
    known.put(type, value);
    for (Class<?> iface : type.getInterfaces()) {
      known.putIfAbsent(iface, value);
    }
  }

  private boolean hasInjectAnnotation(java.lang.annotation.Annotation[] annotations) {
    if (annotations == null) {
      return false;
    }
    for (java.lang.annotation.Annotation annotation : annotations) {
      String name = annotation.annotationType().getName();
      if (name.equals("com.google.inject.Inject") || name.equals("jakarta.inject.Inject") || name.equals("javax.inject.Inject")) {
        return true;
      }
    }
    return false;
  }

  private boolean hasProvidesAnnotation(java.lang.annotation.Annotation[] annotations) {
    if (annotations == null) {
      return false;
    }
    for (java.lang.annotation.Annotation annotation : annotations) {
      if (annotation.annotationType().getName().equals("com.google.inject.Provides")) {
        return true;
      }
    }
    return false;
  }

  private boolean isSingleton(Class<?> type) {
    return type.isAnnotationPresent(Singleton.class) || hasSingletonAnnotation(type.getAnnotations());
  }

  private boolean hasSingletonAnnotation(java.lang.annotation.Annotation[] annotations) {
    if (annotations == null) {
      return false;
    }
    for (java.lang.annotation.Annotation annotation : annotations) {
      String name = annotation.annotationType().getName();
      if (name.equals("com.google.inject.Singleton")
          || name.equals("javax.inject.Singleton")
          || name.equals("jakarta.inject.Singleton")) {
        return true;
      }
    }
    return false;
  }

  private Object defaultValue(Class<?> returnType) {
    if (returnType == void.class) {
      return null;
    }
    if (!returnType.isPrimitive()) {
      return null;
    }
    if (returnType == boolean.class) {
      return false;
    }
    if (returnType == char.class) {
      return '\0';
    }
    if (returnType == byte.class) {
      return (byte) 0;
    }
    if (returnType == short.class) {
      return (short) 0;
    }
    if (returnType == int.class) {
      return 0;
    }
    if (returnType == long.class) {
      return 0L;
    }
    if (returnType == float.class) {
      return 0f;
    }
    if (returnType == double.class) {
      return 0d;
    }
    return null;
  }

  private record ProviderMethod(Module module, Method method) {}
}
