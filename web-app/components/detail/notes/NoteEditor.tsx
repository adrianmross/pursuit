"use client"

import { useEffect, useRef, useState, type ReactNode } from "react"
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands"
import { markdown, markdownLanguage } from "@codemirror/lang-markdown"
import { syntaxTree } from "@codemirror/language"
import { EditorSelection, EditorState, Prec, type Range } from "@codemirror/state"
import { Decoration, EditorView, keymap, placeholder as placeholderText, ViewPlugin, WidgetType, type DecorationSet, type ViewUpdate } from "@codemirror/view"
import { vim } from "@replit/codemirror-vim"
import { Bold, CircleHelp, Heading2, List, ListChecks } from "lucide-react"
import { ApiError, cn, Markdown, revealEnabled, usePref } from "@adrianmross/appkit-ui"
import { Button } from "@adrianmross/appkit-ui/ui/button"

// How long after the last key a note saves by itself.
const IDLE = 1200

// Text that could not be saved yet (offline, or the note changed elsewhere),
// kept while its editor is closed so moving around never loses it.
const drafts = new Map<string, { text: string; base: string; version: number }>()

class Bullet extends WidgetType {
  eq() {
    return true
  }
  toDOM() {
    const el = document.createElement("span")
    el.className = "cm-bullet"
    el.textContent = "•"
    return el
  }
}

class Tick extends WidgetType {
  constructor(readonly done: boolean) {
    super()
  }
  eq(other: Tick) {
    return other.done === this.done
  }
  toDOM(view: EditorView) {
    const el = document.createElement("input")
    el.type = "checkbox"
    el.checked = this.done
    el.disabled = view.state.readOnly
    el.className = "cm-tick"
    el.setAttribute("aria-label", "Done")
    el.onchange = () => {
      const at = view.posAtDOM(el)
      view.dispatch({ changes: { from: at + 1, to: at + 2, insert: this.done ? " " : "x" } })
    }
    return el
  }
}

// A small arrow after a link opens it, so a click on its text can edit it.
class OpenLink extends WidgetType {
  constructor(readonly href: string) {
    super()
  }
  eq(other: OpenLink) {
    return other.href === this.href
  }
  toDOM() {
    const el = document.createElement("a")
    el.href = this.href
    el.target = "_blank"
    el.rel = "noopener noreferrer"
    el.className = "cm-open"
    el.textContent = "↗"
    el.setAttribute("aria-label", `Open ${this.href}`)
    return el
  }
}

const hide = Decoration.replace({})
const line = (cls: string) => Decoration.line({ class: cls })
const mark = (cls: string) => Decoration.mark({ class: cls })

// Markdown drawn as what it means. The symbols come back only where the
// cursor is, so they can still be edited.
function draw(view: EditorView): DecorationSet {
  const { state } = view
  const out: Range<Decoration>[] = []
  const near = (from: number, to: number) => view.hasFocus && state.selection.ranges.some((r) => r.from <= to && r.to >= from)
  const eachLine = (from: number, to: number, cls: string) => {
    for (let n = state.doc.lineAt(from).number; n <= state.doc.lineAt(to).number; n++) out.push(line(cls).range(state.doc.line(n).from))
  }
  const link = (href: string, at: number) => /^(https?:\/\/|mailto:)/i.test(href) && out.push(Decoration.widget({ widget: new OpenLink(href), side: 1 }).range(at))
  for (const { from, to } of view.visibleRanges)
    syntaxTree(state).iterate({
      from,
      to,
      enter: (node) => {
        const parent = node.node.parent
        const text = () => state.doc.sliceString(node.from, node.to)
        const at = state.doc.lineAt(node.from)
        if (/^ATXHeading/.test(node.name)) {
          out.push(line(/\?\s*#*\s*$/.test(text()) ? "cm-ask" : `cm-h cm-h${node.name.slice(-1)}`).range(at.from))
        } else if (node.name === "HeaderMark" && /^ATX/.test(parent?.name ?? "")) {
          // The mark and its space; a closing run of # takes the space before it.
          const opening = node.from === parent!.from
          if (!near(at.from, at.to)) out.push(hide.range(opening ? node.from : Math.max(at.from, node.from - 1), opening ? Math.min(at.to, node.to + 1) : node.to))
        } else if (node.name === "StrongEmphasis") out.push(mark("cm-strong").range(node.from, node.to))
        else if (node.name === "Emphasis") out.push(mark("cm-em").range(node.from, node.to))
        else if (node.name === "Strikethrough") out.push(mark("cm-strike").range(node.from, node.to))
        else if (node.name === "InlineCode") out.push(mark("cm-code").range(node.from, node.to))
        else if (node.name === "FencedCode") eachLine(node.from, node.to, "cm-block")
        else if (node.name === "Blockquote") eachLine(node.from, node.to, "cm-quote")
        else if (node.name === "QuoteMark") {
          if (!near(at.from, at.to)) out.push(hide.range(node.from, Math.min(at.to, node.to + 1)))
        } else if (node.name === "EmphasisMark" || node.name === "StrikethroughMark" || (node.name === "CodeMark" && parent?.name === "InlineCode")) {
          if (parent && !near(parent.from, parent.to)) out.push(hide.range(node.from, node.to))
        } else if (node.name === "Link") {
          const url = node.node.getChild("URL")
          if (!url) return
          out.push(mark("cm-link").range(node.from, node.to))
          link(state.doc.sliceString(url.from, url.to), node.to)
          if (near(node.from, node.to)) return
          // [text](url): everything but the text goes.
          const close = node.node.getChildren("LinkMark")[1]
          if (close && state.doc.lineAt(node.from).number === state.doc.lineAt(node.to).number) out.push(hide.range(node.from, node.from + 1), hide.range(close.from, node.to))
        } else if (node.name === "URL" && parent?.name !== "Link" && parent?.name !== "Image") {
          out.push(mark("cm-link").range(node.from, node.to))
          link(text(), node.to)
        } else if (node.name === "ListMark") {
          if (parent?.getChild("Task")) out.push(hide.range(node.from, Math.min(at.to, node.to + 1)))
          else if (/^[-*+]$/.test(text()) && !near(node.from, node.to)) out.push(Decoration.replace({ widget: new Bullet() }).range(node.from, node.to))
        } else if (node.name === "TaskMarker") {
          const done = /x/i.test(text())
          if (done) out.push(line("cm-done").range(at.from))
          out.push(Decoration.replace({ widget: new Tick(done) }).range(node.from, Math.min(at.to, node.to + 1)))
        }
      },
    })
  return Decoration.set(out, true)
}

const drawn = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet
    constructor(view: EditorView) {
      this.decorations = draw(view)
    }
    update(u: ViewUpdate) {
      if (u.docChanged || u.selectionSet || u.viewportChanged || u.focusChanged || syntaxTree(u.startState) !== syntaxTree(u.state)) this.decorations = draw(u.view)
    }
  },
  { decorations: (p) => p.decorations },
)

const mono = "var(--font-mono, ui-monospace, monospace)"
const theme = EditorView.theme({
  "&": { backgroundColor: "transparent", color: "var(--foreground)", fontSize: "inherit" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: "inherit", lineHeight: "1.65" },
  ".cm-content": { padding: "4px 0", minHeight: "inherit", caretColor: "var(--foreground)" },
  ".cm-line": { padding: "0 8px" },
  ".cm-cursor": { borderLeftColor: "var(--foreground)" },
  ".cm-placeholder": { color: "var(--muted-foreground)", opacity: "0.7" },
  ".cm-selectionBackground, &.cm-focused .cm-selectionBackground": { backgroundColor: "color-mix(in oklab, var(--foreground) 15%, transparent)" },
  ".cm-h": { fontWeight: "600", paddingTop: "6px" },
  ".cm-h1": { fontSize: "1.25em" },
  ".cm-h2": { fontSize: "1.1em" },
  ".cm-ask": { fontWeight: "600", borderLeft: "2px solid var(--foreground)", marginLeft: "8px" },
  ".cm-strong": { fontWeight: "600" },
  ".cm-em": { fontStyle: "italic" },
  ".cm-strike": { textDecoration: "line-through" },
  ".cm-code": { fontFamily: mono, fontSize: "0.9em", backgroundColor: "var(--muted)", borderRadius: "3px" },
  ".cm-block": { fontFamily: mono, fontSize: "0.9em", backgroundColor: "var(--muted)" },
  ".cm-quote": { borderLeft: "2px solid var(--border)", marginLeft: "8px", color: "var(--muted-foreground)" },
  ".cm-link": { textDecoration: "underline", textUnderlineOffset: "3px", overflowWrap: "anywhere" },
  ".cm-open": { padding: "0 4px", color: "var(--muted-foreground)" },
  ".cm-bullet": { color: "var(--muted-foreground)" },
  ".cm-tick": { width: "15px", height: "15px", margin: "0 8px 0 0", verticalAlign: "-2px", accentColor: "var(--foreground)", cursor: "pointer" },
  ".cm-done": { color: "var(--muted-foreground)", textDecoration: "line-through" },
})

const PREFIX = /^(\s*)(#{1,6}\s+|[-*+]\s+(?:\[[ xX]\]\s+)?|\d+[.)]\s+|>\s+)?/

// Gives the picked lines this start, or takes it away when they all have it.
function start(view: EditorView, prefix: string, end = "") {
  const { state } = view
  const { from, to } = state.selection.main
  const lines = []
  for (let n = state.doc.lineAt(from).number; n <= state.doc.lineAt(to).number; n++) lines.push(state.doc.line(n))
  const found = lines.map((l) => l.text.match(PREFIX)!)
  const off = !end && found.every((m) => m[2] === prefix)
  const changes = lines.flatMap((l, i) => {
    const at = l.from + found[i][1].length
    return [
      { from: at, to: at + (found[i][2]?.length ?? 0), insert: off ? "" : prefix },
      ...(end && !l.text.trimEnd().endsWith(end) ? [{ from: l.to, insert: end }] : []),
    ]
  })
  const set = state.changes(changes)
  // The cursor keeps its place in the text, before an added "?".
  view.dispatch({ changes: set, selection: from === to ? { anchor: Math.max(set.mapPos(from, -1), set.mapPos(lines[0].from + found[0][0].length, end && !lines[0].text.slice(found[0][0].length) ? -1 : 1)) } : undefined })
  view.focus()
}

// Wraps the selection, or unwraps it.
function wrap(view: EditorView, by: string) {
  view.dispatch(
    view.state.changeByRange((r) => {
      const { doc } = view.state
      if (doc.sliceString(r.from - by.length, r.from) === by && doc.sliceString(r.to, r.to + by.length) === by)
        return { changes: [{ from: r.from - by.length, to: r.from }, { from: r.to, to: r.to + by.length }], range: EditorSelection.range(r.from - by.length, r.to - by.length) }
      return { changes: [{ from: r.from, insert: by }, { from: r.to, insert: by }], range: EditorSelection.range(r.from + by.length, r.to + by.length) }
    }),
  )
  view.focus()
  return true
}

const TOOLS: { name: string; icon: ReactNode; run: (v: EditorView) => void }[] = [
  { name: "Heading", icon: <Heading2 />, run: (v) => start(v, "## ") },
  { name: "Bold", icon: <Bold />, run: (v) => wrap(v, "**") },
  { name: "List", icon: <List />, run: (v) => start(v, "- ") },
  { name: "Checklist", icon: <ListChecks />, run: (v) => start(v, "- [ ] ") },
  { name: "Question", icon: <CircleHelp />, run: (v) => start(v, "### ", "?") },
]

type State = { kind: "idle" | "saving" | "saved" } | { kind: "error"; text: string } | { kind: "clash" }

// One note, written where it is read. It saves a moment after you stop
// typing, and on click out, ⌘↵ and leaving. onSave gets the version the text
// is based on and resolves to the new one; md and version bring in changes
// made elsewhere. When both sides changed, nothing is overwritten: you pick.
export function NoteEditor({ id, md, version, writable, label, placeholder, onSave, autoFocus = false, reveal = false, tools = false, className }: { id: string; md: string; version: number; writable: boolean; label: string; placeholder: string; onSave: (md: string, version: number, was: string) => Promise<number | void>; autoFocus?: boolean; reveal?: boolean; tools?: boolean; className?: string }) {
  const host = useRef<HTMLDivElement>(null)
  const view = useRef<EditorView | null>(null)
  const latest = useRef({ md, version, onSave })
  const sync = useRef({ base: md.trim(), version, sent: null as string | null, clash: false, timer: 0 })
  const flush = useRef<() => void>(() => {})
  const [state, setState] = useState<State>({ kind: "idle" })
  const vimOn = usePref("vimKeys") === "on"
  // Text reveal, Everywhere: the note decodes into place, then can be edited.
  const [decoding, setDecoding] = useState(() => reveal && !!md.trim() && revealEnabled("other"))
  useEffect(() => {
    const t = window.setTimeout(() => setDecoding(false), 400)
    return () => window.clearTimeout(t)
  }, [])

  useEffect(() => {
    latest.current = { md, version, onSave }
  })

  useEffect(() => {
    if (!host.current) return
    const s = sync.current
    const draft = drafts.get(id)
    drafts.delete(id)
    s.base = draft?.base ?? latest.current.md.trim()
    s.version = draft?.version ?? latest.current.version
    s.clash = !!draft && latest.current.md.trim() !== draft.base
    const text = () => v.state.doc.toString().trim()
    const later = () => {
      window.clearTimeout(s.timer)
      s.timer = window.setTimeout(() => void save(), IDLE)
    }
    let open = true
    const save = async () => {
      window.clearTimeout(s.timer)
      const now = text()
      if (s.sent !== null || s.clash || now === s.base) return
      s.sent = now
      setState({ kind: "saving" })
      try {
        s.version = Math.max(s.version, (await latest.current.onSave(now, s.version, s.base)) ?? 0)
        s.base = now
        drafts.delete(id)
        setState({ kind: "saved" })
      } catch (err) {
        if (!open) drafts.set(id, { text: now, base: s.base, version: s.version })
        // Changed elsewhere: the newer copy is on its way in as md.
        if (err instanceof ApiError && err.status === 409) setState({ kind: "idle" })
        else setState({ kind: "error", text: err instanceof ApiError ? err.message : "You may be offline." })
      } finally {
        s.sent = null
        if (open && text() !== s.base && !s.clash) later()
      }
    }
    flush.current = () => void save()
    const v = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: draft?.text ?? latest.current.md,
        extensions: [
          Prec.highest(
            keymap.of([
              { key: "Mod-Enter", run: () => (void save(), true) },
              { key: "Mod-b", run: (e) => wrap(e, "**") },
              { key: "Mod-i", run: (e) => wrap(e, "*") },
            ]),
          ),
          vimOn ? vim() : [],
          history(),
          markdown({ base: markdownLanguage }),
          drawn,
          keymap.of([...defaultKeymap, ...historyKeymap]),
          EditorView.lineWrapping,
          EditorState.readOnly.of(!writable),
          EditorView.editable.of(writable),
          EditorView.contentAttributes.of({ "aria-label": label, spellcheck: "true", autocapitalize: "sentences" }),
          placeholderText(placeholder),
          EditorView.updateListener.of((u) => {
            if (u.docChanged && u.transactions.some((t) => !t.isUserEvent("sync")) && !s.clash) later()
          }),
          EditorView.domEventHandlers({ blur: () => void save() }),
          theme,
        ],
      }),
    })
    view.current = v
    if (s.clash) setState({ kind: "clash" })
    else if (draft) later()
    const onHide = () => document.visibilityState === "hidden" && void save()
    const onLeave = (e: BeforeUnloadEvent) => {
      if (text() === s.base) return
      void save()
      e.preventDefault()
    }
    document.addEventListener("visibilitychange", onHide)
    window.addEventListener("beforeunload", onLeave)
    return () => {
      open = false
      document.removeEventListener("visibilitychange", onHide)
      window.removeEventListener("beforeunload", onLeave)
      if (text() !== s.base && (s.clash || s.sent !== null)) drafts.set(id, { text: text(), base: s.sent ?? s.base, version: s.version })
      else void save()
      window.clearTimeout(s.timer)
      v.destroy()
      view.current = null
    }
    // Made once per note; changes to md arrive through the effect below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id, writable, vimOn])

  useEffect(() => {
    if (autoFocus) view.current?.focus()
  }, [autoFocus])

  const replace = (text: string) => {
    const v = view.current
    if (!v) return
    const at = Math.min(v.state.selection.main.head, text.length)
    v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: text }, selection: { anchor: at }, userEvent: "sync" })
  }

  // A newer copy came in: from this editor's own save, or from elsewhere.
  useEffect(() => {
    const s = sync.current
    const v = view.current
    const next = md.trim()
    if (!v || version < s.version) return
    s.version = version
    if (next === s.base || next === s.sent) return
    if (v.state.doc.toString().trim() === s.base) {
      s.base = next
      replace(md)
    } else {
      s.clash = true
      setState({ kind: "clash" })
    }
  }, [md, version])

  const settle = (mine: boolean) => {
    const s = sync.current
    s.clash = false
    s.base = latest.current.md.trim()
    s.version = latest.current.version
    setState({ kind: "idle" })
    if (mine) flush.current()
    else replace(latest.current.md)
  }

  return (
    <div className="flex min-w-0 flex-col gap-1">
      {tools && writable && (
        <div role="toolbar" aria-label="Format" className="-ml-1 flex gap-0.5 text-muted-foreground">
          {TOOLS.map((t) => (
            // Keeping the press from taking focus keeps the selection.
            <Button key={t.name} type="button" size="icon-sm" variant="ghost" aria-label={t.name} title={t.name} onMouseDown={(e) => e.preventDefault()} onClick={() => view.current && t.run(view.current)}>
              {t.icon}
            </Button>
          ))}
        </div>
      )}
      {decoding && <Markdown md={md} active />}
      <div ref={host} className={cn(decoding && "hidden", "-mx-2 rounded-md text-base transition-colors sm:text-sm", writable && "hover:bg-muted/40 focus-within:bg-muted/40", className)} />
      {state.kind === "clash" ? (
        <div role="alert" className="flex flex-wrap items-center gap-2 rounded-md border px-3 py-2 text-xs">
          <span className="min-w-40 flex-1">This note also changed somewhere else.</span>
          <Button size="xs" variant="outline" onClick={() => settle(false)}>
            Use theirs
          </Button>
          <Button size="xs" variant="outline" onClick={() => settle(true)}>
            Keep mine
          </Button>
        </div>
      ) : state.kind === "error" ? (
        <p role="alert" className="text-xs text-destructive">
          Not saved. {state.text}{" "}
          <button type="button" className="underline" onClick={() => flush.current()}>
            Try again
          </button>
        </p>
      ) : (
        writable && (
          <p role="status" className="h-4 text-xs text-muted-foreground">
            {state.kind === "saving" ? "Saving…" : state.kind === "saved" ? "Saved" : ""}
          </p>
        )
      )}
    </div>
  )
}
