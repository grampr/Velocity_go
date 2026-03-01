package org.slf4j;

public interface Logger {
  String getName();
  default boolean isTraceEnabled() { return false; }
  default boolean isDebugEnabled() { return true; }
  default boolean isInfoEnabled() { return true; }
  default boolean isWarnEnabled() { return true; }
  default boolean isErrorEnabled() { return true; }

  default void info(String msg) {}
  default void info(String msg, Object arg) {}
  default void info(String msg, Object arg1, Object arg2) {}
  default void warn(String msg) {}
  default void warn(String msg, Object arg) {}
  default void warn(String msg, Throwable t) {}
  default void error(String msg) {}
  default void error(String msg, Object arg) {}
  default void error(String msg, Throwable t) {}
  default void debug(String msg) {}
  default void debug(String msg, Object arg) {}
  default void debug(String msg, Throwable t) {}
  default void trace(String msg) {}
  default void trace(String msg, Object arg) {}
  default void trace(String msg, Object arg1, Object arg2) {}
  default void trace(String msg, Throwable t) {}
}
