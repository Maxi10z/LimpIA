import type {
  DuplicateGroup,
  FileEntry,
  ScanHistory,
  SystemSummary,
} from '../types/models'

// Clearly marked demonstration data used ONLY when the backend has not yet executed a real scan
// or when running in standalone Vite browser mode outside Wails v3.
export const DEMO_SYSTEM_SUMMARY: SystemSummary = {
  hostname: 'DEMO-WORKSTATION',
  os: 'windows',
  platform: 'Windows 11 Pro (Demo)',
  platformVersion: '24H2',
  arch: 'amd64',
  totalBytes: 1024 * 1024 * 1024 * 1000,
  usedBytes: 1024 * 1024 * 1024 * 612,
  freeBytes: 1024 * 1024 * 1024 * 388,
  drives: [
    {
      device: 'C:',
      mountpoint: 'C:\\',
      fstype: 'NTFS',
      totalBytes: 1024 * 1024 * 1024 * 500,
      usedBytes: 1024 * 1024 * 1024 * 342,
      freeBytes: 1024 * 1024 * 1024 * 158,
      usedPercent: 68.4,
    },
    {
      device: 'D:',
      mountpoint: 'D:\\',
      fstype: 'NTFS',
      totalBytes: 1024 * 1024 * 1024 * 500,
      usedBytes: 1024 * 1024 * 1024 * 270,
      freeBytes: 1024 * 1024 * 1024 * 230,
      usedPercent: 54.0,
    },
  ],
}

export const DEMO_STORAGE_CATEGORIES = [
  { name: 'Videos', sizeGB: 210, color: '#3b82f6' },
  { name: 'Documentos', sizeGB: 95, color: '#10b981' },
  { name: 'Imágenes', sizeGB: 82, color: '#f59e0b' },
  { name: 'Instaladores', sizeGB: 48, color: '#ef4444' },
  { name: 'Temporales / Caché', sizeGB: 34, color: '#8b5cf6' },
  { name: 'Otros', sizeGB: 143, color: '#64748b' },
]

export const DEMO_LARGE_FILES: FileEntry[] = [
  {
    id: 1,
    scanId: 0,
    name: 'backup_2025.zip',
    path: 'D:\\Backups\\backup_2025.zip',
    extension: '.zip',
    sizeBytes: 1024 * 1024 * 1024 * 18.4,
    modifiedAt: '2025-11-12T10:30:00Z',
    isDir: false,
    isInaccessible: false,
    isSymlink: false,
    category: 'archive',
  },
  {
    id: 2,
    scanId: 0,
    name: 'ubuntu-24.04-desktop.iso',
    path: 'C:\\Users\\Demo\\Downloads\\ubuntu-24.04-desktop.iso',
    extension: '.iso',
    sizeBytes: 1024 * 1024 * 1024 * 5.8,
    modifiedAt: '2025-09-04T14:15:00Z',
    isDir: false,
    isInaccessible: false,
    isSymlink: false,
    category: 'other',
  },
  {
    id: 3,
    scanId: 0,
    name: 'render_final_4k.mp4',
    path: 'D:\\Videos\\render_final_4k.mp4',
    extension: '.mp4',
    sizeBytes: 1024 * 1024 * 1024 * 4.2,
    modifiedAt: '2026-01-20T18:40:00Z',
    isDir: false,
    isInaccessible: false,
    isSymlink: false,
    category: 'video',
  },
]

export const DEMO_DUPLICATES: DuplicateGroup[] = [
  {
    id: 1,
    scanId: 0,
    sha256: 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
    sizeBytes: 1024 * 1024 * 245,
    fileCount: 3,
    recoverableBytes: 1024 * 1024 * 490,
    filePaths: [
      'C:\\Users\\Demo\\Downloads\\instalador_sdk.zip',
      'D:\\Archivo\\instalador_sdk.zip',
      'D:\\Backups\\instalador_sdk.zip',
    ],
  },
  {
    id: 2,
    scanId: 0,
    sha256: '9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08',
    sizeBytes: 1024 * 1024 * 118,
    fileCount: 2,
    recoverableBytes: 1024 * 1024 * 118,
    filePaths: [
      'C:\\Users\\Demo\\Pictures\\evento_2024.mov',
      'D:\\Fotos\\evento_2024_copia.mov',
    ],
  },
]

export const DEMO_HISTORY: ScanHistory[] = [
  {
    id: 1,
    status: 'completed',
    rootPaths: ['C:\\Users\\Demo'],
    startedAt: '2026-12-20T19:00:00Z',
    completedAt: '2026-12-20T19:02:14Z',
    filesFound: 48210,
    dirsScanned: 6120,
    inaccessibleCount: 14,
    totalBytes: 1024 * 1024 * 1024 * 128,
    duplicatesFound: 342,
    recoverableBytes: 1024 * 1024 * 1024 * 14.2,
  },
]
