package com.velocitypowered.api.command;

public interface Command {
  default void execute(CommandSource source, String[] args) {}
}
