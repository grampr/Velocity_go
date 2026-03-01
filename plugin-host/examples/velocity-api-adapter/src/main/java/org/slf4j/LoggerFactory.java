package org.slf4j;

public final class LoggerFactory {
  private LoggerFactory() {}

  public static Logger getLogger(Class<?> clazz) {
    String name = clazz == null ? "unknown" : clazz.getName();
    return new StdErrLogger(name);
  }

  public static Logger getLogger(String name) {
    return new StdErrLogger(name == null ? "unknown" : name);
  }

  private static final class StdErrLogger implements Logger {
    private final String name;

    private StdErrLogger(String name) {
      this.name = name;
    }

    @Override
    public String getName() {
      return name;
    }

    @Override
    public void info(String msg) {
      System.err.println("[slf4j][INFO][" + name + "] " + msg);
    }

    @Override
    public void warn(String msg) {
      System.err.println("[slf4j][WARN][" + name + "] " + msg);
    }

    @Override
    public void warn(String msg, Throwable t) {
      System.err.println("[slf4j][WARN][" + name + "] " + msg + " cause=" + (t == null ? "null" : t.getMessage()));
      if (t != null) {
        t.printStackTrace(System.err);
      }
    }

    @Override
    public void error(String msg) {
      System.err.println("[slf4j][ERROR][" + name + "] " + msg);
    }

    @Override
    public void error(String msg, Throwable t) {
      System.err.println("[slf4j][ERROR][" + name + "] " + msg + " cause=" + (t == null ? "null" : t.getMessage()));
      if (t != null) {
        t.printStackTrace(System.err);
      }
    }

    @Override
    public void debug(String msg) {
      System.err.println("[slf4j][DEBUG][" + name + "] " + msg);
    }

    @Override
    public void debug(String msg, Throwable t) {
      System.err.println("[slf4j][DEBUG][" + name + "] " + msg + " cause=" + (t == null ? "null" : t.getMessage()));
    }

    @Override
    public void trace(String msg) {
      // intentionally quiet
    }

    @Override
    public void trace(String msg, Object arg) {
      // intentionally quiet
    }

    @Override
    public void trace(String msg, Object arg1, Object arg2) {
      // intentionally quiet
    }

    @Override
    public void trace(String msg, Throwable t) {
      // intentionally quiet
    }
  }
}
