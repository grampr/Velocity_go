package com.google.inject;

public interface Injector {
  <T> T getInstance(Class<T> type);
  Injector createChildInjector(Module... modules);
}
