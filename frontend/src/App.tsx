import { useEffect } from 'react'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Layout } from './components/layout/Layout'
import { DashboardPage } from './pages/DashboardPage'
import { RecommendationsPage } from './pages/RecommendationsPage'
import { TempFilesPage } from './pages/TempFilesPage'
import { ScanPage } from './pages/ScanPage'
import { OldFilesPage } from './pages/OldFilesPage'
import { DuplicatesPage } from './pages/DuplicatesPage'
import { LargeFilesPage } from './pages/LargeFilesPage'
import { EmptyFoldersPage } from './pages/EmptyFoldersPage'
import { CleanupPage } from './pages/CleanupPage'
import { HistoryPage } from './pages/HistoryPage'
import { SettingsPage } from './pages/SettingsPage'
import { useAppStore } from './stores/useAppStore'
import { onScanProgress } from './services/api'
import { SafetyChatDrawer } from './components/assistant/SafetyChatDrawer'

export function App() {
  const hydrateFromBackend = useAppStore((s) => s.hydrateFromBackend)
  const setScanProgress = useAppStore((s) => s.setScanProgress)
  const loadScanResults = useAppStore((s) => s.loadScanResults)

  useEffect(() => {
    void hydrateFromBackend()
    const unsubscribe = onScanProgress((progress) => {
      setScanProgress(progress)
      if (progress.status === 'completed' && progress.scanId > 0) {
        void loadScanResults(progress.scanId)
      }
    })
    return unsubscribe
  }, [hydrateFromBackend, setScanProgress, loadScanResults])

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<DashboardPage />} />
          <Route path="recommendations" element={<RecommendationsPage />} />
          <Route path="temp-files" element={<TempFilesPage />} />
          <Route path="scan" element={<ScanPage />} />
          <Route path="old-files" element={<OldFilesPage />} />
          <Route path="duplicates" element={<DuplicatesPage />} />
          <Route path="large-files" element={<LargeFilesPage />} />
          <Route path="empty-folders" element={<EmptyFoldersPage />} />
          <Route path="cleanup" element={<CleanupPage />} />
          <Route path="history" element={<HistoryPage />} />
          <Route path="settings" element={<SettingsPage />} />
        </Route>
      </Routes>
      <SafetyChatDrawer />
    </BrowserRouter>
  )
}

export default App
