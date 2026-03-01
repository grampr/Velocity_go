package com.google.inject.matcher;

public final class Matchers {
  private Matchers() {}

  public static <T> Matcher<T> any() {
    return t -> true;
  }
}
