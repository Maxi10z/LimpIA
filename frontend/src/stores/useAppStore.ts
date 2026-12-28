import { create } from 'zustand'
import type { ScanHistory, ScanProgress, SystemSummary } from '../types/models'
import { DEMO_HISTORY, DEMO_SYSTEM_SUMMARY } from '../services/demoData'
import { smartCleanerApi } from '../services/api'

interface AppState {
  theme: 'dark' | 'light'
  isDemoData: boolean
  systemInfo: SystemSummary
  scanHistory: ScanHistory[]
  scanProgress: ScanProgress | null
  toggleTheme: () => void
  setSystemInfo: (info: SystemSummary, isDemo: boolean) => void
  setScanProgress: (progress: ScanProgress | null) => void
  hydrateFromBackend: () => Promise<void>
}

export const useAppStore = create<AppState>((set) => ({
  theme: 'dark',
  isDemoData: true,
  systemInfo: DEMO_SYSTEM_SUMMARY,
  scanHistory: DEMO_HISTORY,
  scanProgress: null,
  toggleTheme: () =>
    set((state) => {
      const next = state.theme === 'dark' ? 'light' : 'dark'
      document.documentElement.classList.toggle('dark', next === 'dark')
      return { theme: next }
    }),
  setSystemInfo: (info, isDemo) => set({ systemInfo: info, isDemoData: isDemo }),
  setScanProgress: (progress) => set({ scanProgress: progress }),
  hydrateFromBackend: async () => {
    try {
      const [sysInfo, history] = await Promise.all([
        smartCleanerApi.getSystemInfo(),
        smartCleanerApi.getScanHistory(20),
      ])
      if (sysInfo) {
        set({
          systemInfo: sysInfo,
          scanHistory: history ?? [],
          isDemoData: false,
        })
      }
    } catch {
      // Keep demo data if the Wails runtime is not attached or fails.
    }
  },
}))
