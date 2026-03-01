package com.velocitypowered.api.command;

import com.mojang.brigadier.tree.LiteralCommandNode;

public final class BrigadierCommand implements Command {
  private final LiteralCommandNode<?> node;

  public BrigadierCommand(LiteralCommandNode<?> node) {
    this.node = node;
  }

  public LiteralCommandNode<?> getNode() {
    return node;
  }
}
