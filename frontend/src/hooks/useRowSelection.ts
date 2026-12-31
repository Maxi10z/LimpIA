import { useCallback, useState } from 'react'

export function useRowSelection() {
  const [selected, setSelected] = useState<Set<string>>(new Set())

  const toggleRow = useCallback((id: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }, [])

  const toggleAll = useCallback((ids: string[], checked: boolean) => {
    setSelected((prev) => {
      const next = new Set(prev)
      for (const id of ids) {
        if (checked) next.add(id)
        else next.delete(id)
      }
      return next
    })
  }, [])

  const clearSelection = useCallback(() => setSelected(new Set()), [])

  return { selected, toggleRow, toggleAll, clearSelection }
}
