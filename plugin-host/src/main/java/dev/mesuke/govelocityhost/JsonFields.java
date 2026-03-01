package dev.mesuke.govelocityhost;

import java.util.regex.Matcher;
import java.util.regex.Pattern;

final class JsonFields {
  String findString(String json, String key) {
    Pattern pattern = Pattern.compile("\\\"" + Pattern.quote(key) + "\\\"\\s*:\\s*\\\"((?:\\\\.|[^\\\\\\\"])*)\\\"");
    Matcher matcher = pattern.matcher(json);
    if (!matcher.find()) {
      return null;
    }
    return unescape(matcher.group(1));
  }

  int findInt(String json, String key, int defaultValue) {
    Pattern pattern = Pattern.compile("\\\"" + Pattern.quote(key) + "\\\"\\s*:\\s*(-?\\d+)");
    Matcher matcher = pattern.matcher(json);
    if (!matcher.find()) {
      return defaultValue;
    }
    try {
      return Integer.parseInt(matcher.group(1));
    } catch (NumberFormatException ignored) {
      return defaultValue;
    }
  }

  private String unescape(String value) {
    StringBuilder out = new StringBuilder(value.length());
    boolean esc = false;
    for (int i = 0; i < value.length(); i++) {
      char ch = value.charAt(i);
      if (esc) {
        switch (ch) {
          case '"' -> out.append('"');
          case '\\' -> out.append('\\');
          case '/' -> out.append('/');
          case 'b' -> out.append('\b');
          case 'f' -> out.append('\f');
          case 'n' -> out.append('\n');
          case 'r' -> out.append('\r');
          case 't' -> out.append('\t');
          default -> out.append(ch);
        }
        esc = false;
      } else if (ch == '\\') {
        esc = true;
      } else {
        out.append(ch);
      }
    }

    if (esc) {
      out.append('\\');
    }
    return out.toString();
  }

  static String escape(String value) {
    StringBuilder out = new StringBuilder(value.length() + 8);
    for (int i = 0; i < value.length(); i++) {
      char ch = value.charAt(i);
      switch (ch) {
        case '\\' -> out.append("\\\\");
        case '"' -> out.append("\\\"");
        case '\n' -> out.append("\\n");
        case '\r' -> out.append("\\r");
        case '\t' -> out.append("\\t");
        default -> out.append(ch);
      }
    }
    return out.toString();
  }
}
