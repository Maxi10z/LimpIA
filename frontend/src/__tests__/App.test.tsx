import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import App from '../App'

describe('SmartCleaner App', () => {
  it('renders sidebar navigation and dashboard heading', () => {
    render(<App />)
    expect(screen.getAllByText('SmartCleaner').length).toBeGreaterThan(0)
    expect(screen.getByRole('heading', { name: 'Dashboard' })).toBeInTheDocument()
    expect(screen.getAllByText(/Datos de demostración/i).length).toBeGreaterThan(0)
  })
})
