package com.velocitypowered.api.command;

public final class VelocityBrigadierMessage {
  private final String value;

  public VelocityBrigadierMessage(String value) {
    this.value = value;
  }

  public String value() {
    return value;
  }
}
