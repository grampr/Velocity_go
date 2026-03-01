package com.velocitypowered.api.network;

public final class ProtocolVersion {
  private ProtocolVersion() {}

  public static boolean isSupported(int protocolVersion) {
    return protocolVersion > 0;
  }
}
