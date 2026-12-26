"use client"

import { useEffect, useState } from "react"
import { api, SettingsRow as Row } from "@adrianmross/appkit-ui"
import { NOTES_MOVED } from "@/lib/settings"
import { Spinner } from "@adrianmross/appkit-ui/ui/spinner"
import { ToggleGroup, ToggleGroupItem } from "@adrianmross/appkit-ui/ui/toggle-group"

type Provider = { provider: string; options: { key: string; name: string; available: boolean; location?: string }[] }

// Where notes files live. The app picked here holds the only copy; Pursuit
// reads and writes it there.
export function NotesPanel() {
  const [view, setView] = useState<Provider | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  useEffect(() => {
    api<Provider>("/v1/notes-provider").then(setView, (e: Error) => setError(e.message))
  }, [])
  async function pick(provider: string) {
    if (!provider || provider === view?.provider) return
    setBusy(true)
    setError("")
    try {
      setView(await api<Provider>("/v1/notes-provider", { method: "PATCH", body: { provider } }))
      window.dispatchEvent(new Event(NOTES_MOVED))
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }
  if (!view) return error ? <p className="text-sm text-destructive">{error}</p> : <Spinner className="mx-auto my-6 text-muted-foreground" />
  const obsidian = view.options.find((o) => o.key === "obsidian")
  return (
    <Row
      label="Keep notes files in"
      hint={
        obsidian?.available
          ? `Obsidian keeps each application's notes files as Markdown in the ${obsidian.location} vault, in a folder of its own under Pursuit. Edit them in either app. Switching moves the files you have; going back to Pursuit copies them and leaves the vault as it is. An application's own notes and its rounds' notes stay in Pursuit.`
          : "To keep them in Obsidian, run Pursuit on the computer your vault is on and set PURSUIT_OBSIDIAN_VAULT to the vault's folder."
      }
    >
      <div className="flex items-center gap-2">
        <ToggleGroup type="single" variant="outline" value={view.provider} disabled={busy} onValueChange={(v) => void pick(v)}>
          {view.options.map((o) => (
            <ToggleGroupItem
              key={o.key}
              value={o.key}
              disabled={!o.available}
              className="data-[state=on]:border-primary data-[state=on]:bg-primary data-[state=on]:text-primary-foreground data-[state=on]:hover:bg-primary/90 data-[state=on]:hover:text-primary-foreground"
            >
              {o.name}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        {busy && <Spinner className="text-muted-foreground" />}
      </div>
      {error && <p className="text-sm text-destructive">{error}</p>}
    </Row>
  )
}
