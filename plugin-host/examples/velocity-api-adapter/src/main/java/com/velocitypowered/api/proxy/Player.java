package com.velocitypowered.api.proxy;

import com.velocitypowered.api.command.CommandSource;

import java.util.UUID;

public interface Player extends CommandSource {
  String getUsername();

  default UUID getUniqueId() {
    return new UUID(0L, 0L);
  }
}
