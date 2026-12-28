import { describe, it, expect, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { ScanPage } from '../pages/ScanPage'
import { SettingsPage } from '../pages/SettingsPage'
import { useAppStore } from '../stores/useAppStore'

describe('ScanPage', () => {
  beforeEach(() => {
    useAppStore.setState({ scanProgress: null })
  })

  it('renders available drives and live progress when present', () => {
    useAppStore.setState({
      scanProgress: {
        scanId: 1,
        status: 'running',
        currentPath: 'C:\\Users\\Demo\\file.tmp',
        filesScanned: 120,
        dirsScanned: 14,
        inaccessibleCount: 0,
        bytesScanned: 2048,
        percentEstimate: 45,
        elapsedMs: 500,
      },
    })

    render(<ScanPage />)
    expect(screen.getByRole('heading', { name: 'Análisis del sistema' })).toBeInTheDocument()
    expect(screen.getByText('running')).toBeInTheDocument()
    expect(screen.getByText(/Archivos: 120/i)).toBeInTheDocument()
  })
})

describe('SettingsPage', () => {
  it('updates analysis thresholds in store', () => {
    render(<SettingsPage />)
    const largeInput = screen.getByLabelText(/Archivos grandes \(MB\)/i)
    fireEvent.change(largeInput, { target: { value: '250' } })
    expect(useAppStore.getState().settings.minLargeFileBytes).toBe(250 * 1024 * 1024)

    const oldInput = screen.getByLabelText(/Archivos antiguos \(días\)/i)
    fireEvent.change(oldInput, { target: { value: '365' } })
    expect(useAppStore.getState().settings.oldFileThresholdDays).toBe(365)
  })
})
