import { create } from 'zustand'
import type {
  CategoryStat,
  DuplicateGroup,
  FileEntry,
  ScanHistory,
  ScanProgress,
  SystemSummary,
  UserSettings,
} from '../types/models'
import {
  DEMO_DUPLICATES,
  DEMO_HISTORY,
  DEMO_LARGE_FILES,
  DEMO_SYSTEM_SUMMARY,
} from '../services/demoData'
import { smartCleanerApi } from '../services/api'

const DEFAULT_SETTINGS: UserSettings = {
  theme: 'dark',
  minLargeFileBytes: 100 * 1024 * 1024,
  oldFileThresholdDays: 180,
  defaultAction: 'recycle_bin',
}

interface AppState {
  theme: 'dark' | 'light'
  isDemoData: boolean
  systemInfo: SystemSummary
  scanHistory: ScanHistory[]
  largeFiles: FileEntry[]
  oldFiles: FileEntry[]
  duplicates: DuplicateGroup[]
  categoryStats: CategoryStat[]
  settings: UserSettings
  scanProgress: ScanProgress | null
  pendingCleanupPaths: string[]
  toggleTheme: () => void
  setSystemInfo: (info: SystemSummary, isDemo: boolean) => void
  setScanProgress: (progress: ScanProgress | null) => void
  addPathsToCleanup: (paths: string[]) => void
  clearPendingCleanupPaths: () => void
  hydrateFromBackend: () => Promise<void>
  refreshSystemInfo: () => Promise<void>
  loadScanResults: (scanId: number) => Promise<void>
  updateSettings: (next: Partial<UserSettings>) => Promise<void>
}

export const useAppStore = create<AppState>((set, get) => ({
  theme: 'dark',
  isDemoData: true,
  systemInfo: DEMO_SYSTEM_SUMMARY,
  scanHistory: DEMO_HISTORY,
  largeFiles: DEMO_LARGE_FILES,
  oldFiles: DEMO_LARGE_FILES,
  duplicates: DEMO_DUPLICATES,
  categoryStats: [],
  settings: DEFAULT_SETTINGS,
  scanProgress: null,
  pendingCleanupPaths: [],
  toggleTheme: () =>
    set((state) => {
      const next = state.theme === 'dark' ? 'light' : 'dark'
      document.documentElement.classList.toggle('dark', next === 'dark')
      return { theme: next, settings: { ...state.settings, theme: next } }
    }),
  setSystemInfo: (info, isDemo) => set({ systemInfo: info, isDemoData: isDemo }),
  setScanProgress: (progress) => set({ scanProgress: progress }),
  addPathsToCleanup: (paths) =>
    set((state) => ({
      pendingCleanupPaths: Array.from(new Set([...state.pendingCleanupPaths, ...paths])),
    })),
  clearPendingCleanupPaths: () => set({ pendingCleanupPaths: [] }),
  hydrateFromBackend: async () => {
    try {
      const [sysInfo, history, settings] = await Promise.all([
        smartCleanerApi.getSystemInfo(),
        smartCleanerApi.getScanHistory(20),
        smartCleanerApi.getSettings(),
      ])
      if (sysInfo) {
        const resolvedSettings = settings ?? get().settings
        set({
          systemInfo: sysInfo,
          scanHistory: history ?? [],
          settings: resolvedSettings,
          theme: resolvedSettings.theme === 'light' ? 'light' : 'dark',
          isDemoData: false,
        })
        if (history && history.length > 0) {
          await get().loadScanResults(history[0].id)
        } else {
          set({ largeFiles: [], oldFiles: [], duplicates: [], categoryStats: [] })
        }
      }
    } catch {
      // Keep demo data if the Wails runtime is not attached or fails.
    }
  },
  refreshSystemInfo: async () => {
    try {
      const [sysInfo, history] = await Promise.all([
        smartCleanerApi.getSystemInfo(),
        smartCleanerApi.getScanHistory(20),
      ])
      if (sysInfo) {
        set({
          systemInfo: sysInfo,
          scanHistory: history ?? get().scanHistory,
          isDemoData: false,
        })
      }
    } catch {
      // Keep current values if backend refresh fails.
    }
  },
  loadScanResults: async (scanId: number) => {
    try {
      const { settings } = get()
      const [large, old, dups, cats] = await Promise.all([
        smartCleanerApi.findLargeFiles(scanId, settings.minLargeFileBytes, 100),
        smartCleanerApi.findOldFiles(scanId, settings.oldFileThresholdDays, 100),
        smartCleanerApi.getDuplicates(scanId),
        smartCleanerApi.getCategoryBreakdown(scanId),
      ])
      set({
        largeFiles: large ?? [],
        oldFiles: old ?? [],
        duplicates: dups ?? [],
        categoryStats: cats ?? [],
      })
    } catch {
      // Leave current results unchanged on transient errors.
    }
  },
  updateSettings: async (next: Partial<UserSettings>) => {
    const merged: UserSettings = { ...get().settings, ...next }
    set({ settings: merged })
    if (next.theme) {
      document.documentElement.classList.toggle('dark', next.theme === 'dark')
      set({ theme: next.theme })
    }
    try {
      await smartCleanerApi.saveSettings(merged)
    } catch {
      // Ignore save failures outside Wails runtime.
    }
  },
}))
