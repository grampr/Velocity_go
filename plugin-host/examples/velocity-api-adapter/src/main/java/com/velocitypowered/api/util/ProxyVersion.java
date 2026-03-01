package com.velocitypowered.api.util;

public final class ProxyVersion {
  private final String name;
  private final String version;
  private final String vendor;

  public ProxyVersion(String name, String version, String vendor) {
    this.name = name;
    this.version = version;
    this.vendor = vendor;
  }

  public String getName() {
    return name;
  }

  public String getVersion() {
    return version;
  }

  public String getVendor() {
    return vendor;
  }
}
