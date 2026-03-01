package dev.mesuke.govelocityhost;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;

/**
 * JVM sidecar entrypoint for velocity-go.
 */
public final class PluginHostMain {
  private PluginHostMain() {}

  public static void main(String[] args) throws IOException {
    HostRuntime runtime = new HostRuntime();

    try (BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
         PrintWriter out = new PrintWriter(System.out, true, StandardCharsets.UTF_8)) {

      String line;
      while ((line = in.readLine()) != null) {
        runtime.handleLine(line, out);
      }
    }
  }
}
