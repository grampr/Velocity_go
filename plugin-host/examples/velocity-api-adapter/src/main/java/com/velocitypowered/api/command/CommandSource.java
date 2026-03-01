package com.velocitypowered.api.command;

public interface CommandSource {
  default boolean hasPermission(String permission) {
    return true;
  }
}
