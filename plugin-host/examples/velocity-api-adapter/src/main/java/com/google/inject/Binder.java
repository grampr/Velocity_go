package com.google.inject;

import com.google.inject.matcher.Matcher;
import com.google.inject.spi.TypeListener;

public interface Binder {
  void bindListener(Matcher<? super TypeLiteral<?>> typeMatcher, TypeListener listener);
}
