package com.google.inject.spi;

import com.google.inject.MembersInjector;

public interface TypeEncounter<I> {
  void register(MembersInjector<? super I> membersInjector);
}
