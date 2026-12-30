import { Call, Events } from '@wailsio/runtime'
import type {
  CleanupHistory,
  CleanupPreview,
  DuplicateGroup,
  FileEntry,
  RecommendationItem,
  ScanHistory,
  ScanProgress,
  SystemSummary,
  UserSettings,
} from '../types/models'

const SERVICE_PREFIX = 'smartcleaner/backend/interfaces/desktop.SmartCleanerService'

export function isWailsRuntime(): boolean {
  return (
    typeof window !== 'undefined' &&
    (window.location.protocol === 'wails:' ||
      window.location.hostname === 'wails.localhost' ||
      '_wails' in window)
  )
}

export function onScanProgress(callback: (progress: ScanProgress) => void): () => void {
  if (!isWailsRuntime()) {
    return () => {}
  }
  return Events.On('scan:progress', (event) => {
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
  const result = await Call.ByName(`${SERVICE_PREFIX}.${method}`, ...args)
  return result as T
}

export interface AssistantChatMessage {
  role: 'user' | 'model'
  text: string
}

export interface AssistantReply {
  answer: string
  risk?: 'low' | 'medium' | 'high' | 'blocked'
  safeToDelete?: boolean
  summary: string
  path?: string
  safePaths?: string[]
  reviewPaths?: string[]
  source?: 'local' | 'gemini'
  model?: string
}

export const smartCleanerApi = {
  getSystemInfo: () => callBackend<SystemSummary>('GetSystemInfo'),
  getTempLocations: () => callBackend<string[]>('GetTempLocations'),
  scanTempFiles: (limit = 0) => callBackend<FileEntry[]>('ScanTempFiles', limit),
  askAboutFile: (question: string, targetPath: string) =>
    callBackend<AssistantReply>('AskAboutFile', question, targetPath),
  askGemini: (
    apiKey: string,
    model: string,
    question: string,
    targetPath: string,
    history: AssistantChatMessage[],
  ) => callBackend<AssistantReply>('AskGemini', apiKey, model, question, targetPath, history),
  selectFolder: () => callBackend<string>('SelectFolder'),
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
  getRecommendations: (scanId: number) =>
    callBackend<RecommendationItem[]>('GetRecommendations', scanId),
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
