package com.google.inject;

public class TypeLiteral<T> {
  protected TypeLiteral() {}

  public static <T> TypeLiteral<T> get(Class<T> type) {
    return new TypeLiteral<>();
  }
}
