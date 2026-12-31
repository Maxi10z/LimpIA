export type ScanStatus = 'pending' | 'running' | 'completed' | 'cancelled' | 'failed'

export interface DriveInfo {
  device: string
  mountpoint: string
  fstype: string
  totalBytes: number
  usedBytes: number
  freeBytes: number
  usedPercent: number
}

export interface SystemSummary {
  hostname: string
  os: string
  platform: string
  platformVersion: string
  arch: string
  drives: DriveInfo[]
  totalBytes: number
  usedBytes: number
  freeBytes: number
}

export interface ScanProgress {
  scanId: number
  status: ScanStatus
  currentPath: string
  filesScanned: number
  dirsScanned: number
  inaccessibleCount: number
  bytesScanned: number
  percentEstimate: number
  elapsedMs: number
}

export interface FileEntry {
  id: number
  scanId: number
  name: string
  path: string
  extension: string
  sizeBytes: number
  modifiedAt: string
  isDir: boolean
  isInaccessible: boolean
  isSymlink: boolean
  sha256?: string
  category: string
}

export interface CategoryStat {
  category: string
  totalBytes: number
  fileCount: number
}

export interface DuplicateGroup {
  id: number
  scanId: number
  sha256: string
  sizeBytes: number
  fileCount: number
  recoverableBytes: number
  filePaths: string[]
}

export interface ScanHistory {
  id: number
  status: ScanStatus
  rootPaths: string[]
  startedAt: string
  completedAt?: string
  filesFound: number
  dirsScanned: number
  inaccessibleCount: number
  totalBytes: number
  duplicatesFound: number
  recoverableBytes: number
}

export interface CleanupPreviewItem {
  path: string
  sizeBytes: number
  allowed: boolean
  reason?: string
}

export interface CleanupPreview {
  items: CleanupPreviewItem[]
  totalBytes: number
  blockedCount: number
  requiresApproval: boolean
}

export interface CleanupResult {
  action: 'recycle_bin'
  status: 'preview' | 'completed' | 'failed'
  fileCount: number
  bytesAffected: number
  targetPaths: string[]
  executedAt: string
}

export interface UserSettings {
  theme: 'dark' | 'light'
  minLargeFileBytes: number
  oldFileThresholdDays: number
  defaultAction: 'recycle_bin'
}
