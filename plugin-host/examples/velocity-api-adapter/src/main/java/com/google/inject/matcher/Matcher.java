package com.google.inject.matcher;

public interface Matcher<T> {
  boolean matches(T t);
}
