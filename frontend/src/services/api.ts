import type {
  CleanupHistory,
  CleanupPreview,
  DuplicateGroup,
  FileEntry,
  ScanHistory,
  ScanProgress,
  SystemSummary,
  UserSettings,
} from '../types/models'

type WailsCallFn = (method: string, ...args: unknown[]) => Promise<unknown>
type WailsEventOnFn = (eventName: string, callback: (event: { data?: unknown }) => void) => () => void

declare global {
  interface Window {
    wails?: {
      Call?: {
        ByName?: WailsCallFn
      }
      Events?: {
        On?: WailsEventOnFn
      }
    }
  }
}

const SERVICE_PREFIX = 'smartcleaner/backend/interfaces/desktop.SmartCleanerService'

export function isWailsRuntime(): boolean {
  return typeof window !== 'undefined' && typeof window.wails?.Call?.ByName === 'function'
}

export function onScanProgress(callback: (progress: ScanProgress) => void): () => void {
  if (typeof window === 'undefined' || typeof window.wails?.Events?.On !== 'function') {
    return () => {}
  }
  return window.wails.Events.On('scan:progress', (event) => {
    const payload = (event?.data ?? event) as ScanProgress | undefined
    if (payload && typeof payload === 'object') {
      callback(payload)
    }
  })
}

async function callBackend<T>(method: string, ...args: unknown[]): Promise<T | null> {
  if (!isWailsRuntime()) {
    return null
  }
  const fn = window.wails!.Call!.ByName!
  const result = await fn(`${SERVICE_PREFIX}.${method}`, ...args)
  return result as T
}

export const smartCleanerApi = {
  getSystemInfo: () => callBackend<SystemSummary>('GetSystemInfo'),
  getScanProgress: () => callBackend<ScanProgress>('GetScanProgress'),
  getScanHistory: (limit = 20) => callBackend<ScanHistory[]>('GetScanHistory', limit),
  getScanFiles: (scanId: number, limit = 100, offset = 0) =>
    callBackend<FileEntry[]>('GetScanFiles', scanId, limit, offset),
  findLargeFiles: (scanId: number, minSizeBytes: number, limit = 100) =>
    callBackend<FileEntry[]>('FindLargeFiles', scanId, minSizeBytes, limit),
  findOldFiles: (scanId: number, thresholdDays: number, limit = 100) =>
    callBackend<FileEntry[]>('FindOldFiles', scanId, thresholdDays, limit),
  getDuplicates: (scanId: number) => callBackend<DuplicateGroup[]>('GetDuplicates', scanId),
  findEmptyFolders: (rootPaths: string[]) =>
    callBackend<{ path: string; modifiedAt: string }[]>('FindEmptyFolders', rootPaths),
  getCleanupHistory: (limit = 20) => callBackend<CleanupHistory[]>('GetCleanupHistory', limit),
  previewCleanup: (paths: string[], action: 'quarantine' | 'recycle_bin') =>
    callBackend<CleanupPreview>('PreviewCleanup', {
      paths,
      action,
      authorized: false,
    }),
  requestCleanup: (paths: string[], action: 'quarantine' | 'recycle_bin', authorized: boolean) =>
    callBackend<CleanupHistory>('RequestCleanup', {
      paths,
      action,
      authorized,
    }),
  restoreCleanup: (history: CleanupHistory) => callBackend<number>('RestoreCleanup', history),
  getSettings: () => callBackend<UserSettings>('GetSettings'),
  saveSettings: (settings: UserSettings) => callBackend<void>('SaveSettings', settings),
  startScan: (rootPaths: string[], excludePaths: string[] = []) =>
    callBackend<number>('StartScan', {
      rootPaths,
      excludePaths,
      followSymlinks: false,
      computeDuplicates: true,
      minLargeFileBytes: 100 * 1024 * 1024,
      oldFileThresholdDays: 180,
    }),
  cancelScan: () => callBackend<void>('CancelScan'),
}
