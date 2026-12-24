"use client"

import { useRef, useState } from "react"
import { FileUp } from "lucide-react"
import { api, ApiError } from "@adrianmross/appkit-ui"
import type { ImportResult } from "@/lib/types"
import type { IMPORTERS } from "@/lib/importers"
import { Button } from "@adrianmross/appkit-ui/ui/button"
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from "@adrianmross/appkit-ui/ui/item"
import { Spinner } from "@adrianmross/appkit-ui/ui/spinner"

export function ImportCard({ importer }: { importer: (typeof IMPORTERS)[number] }) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<ImportResult | null>(null)
  const [error, setError] = useState<string | null>(null)

  async function onFile(file: File) {
    setBusy(true)
    setError(null)
    setResult(null)
    try {
      const text = await file.text()
      const imported = await api<ImportResult>(importer.path, { method: "POST", rawBody: { text, contentType: importer.contentType } })
      setResult(imported)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Import failed")
    } finally {
      setBusy(false)
    }
  }

  return (
    <Item variant="outline" size="sm">
      <ItemMedia variant="icon">
        <FileUp />
      </ItemMedia>
      <ItemContent>
        <ItemTitle>{importer.label}</ItemTitle>
        {result && (
          <ItemDescription>
            {result.applications_created} created, {result.applications_updated} updated, {result.skipped} skipped
          </ItemDescription>
        )}
        {error && <ItemDescription className="text-destructive">{error}</ItemDescription>}
      </ItemContent>
      <ItemActions>
        <input
          ref={inputRef}
          type="file"
          accept={importer.accept}
          className="hidden"
          onChange={(event) => {
            const file = event.target.files?.[0]
            if (file) void onFile(file)
            event.target.value = ""
          }}
        />
        <Button variant="outline" size="sm" disabled={busy} onClick={() => inputRef.current?.click()}>
          {busy ? <Spinner /> : <FileUp />} Import {importer.label}
        </Button>
      </ItemActions>
    </Item>
  )
}
