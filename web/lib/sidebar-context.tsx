'use client';

import { createContext, useContext } from 'react';

interface SidebarContextValue {
  open: () => void;
}

const SidebarContext = createContext<SidebarContextValue>({ open: () => {} });

export const SidebarProvider = SidebarContext.Provider;

export function useSidebar(): SidebarContextValue {
  return useContext(SidebarContext);
}
