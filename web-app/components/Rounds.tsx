"use client"

import { Fragment, useState, type ReactNode } from "react"
import { Minus, Plus, X } from "lucide-react"
import { api, ApiError } from "@adrianmross/appkit-ui"
import { cn } from "@adrianmross/appkit-ui"
import { ROUND_STAGES, STAGE_STOPS, type Interview, type Task } from "@/lib/types"
import { Button } from "@adrianmross/appkit-ui/ui/button"
import { Checkbox } from "@adrianmross/appkit-ui/ui/checkbox"
import { Input } from "@adrianmross/appkit-ui/ui/input"

// Every stage is at least one round, as on the progress mark, where a stage
// with none stored fills as one whole piece. That implied round is done once
// the application has reached the stage.
export const shownRounds = (stored: Interview[]) => Math.max(1, stored.length)

// A round carrying anything typed into it takes a second press to delete.
export const hasDetails = (r: Interview) => !!(r.kind || r.interviewer || r.scheduled_at || r.notes)

// A stage's rounds as one pie: a wedge per round, clockwise from the top,
// the first `done` filled. More rounds split the same pie finer.
export function RoundPie({ total, done, className }: { total: number; done: number; className?: string }) {
  const r = 9
  const at = (k: number) => {
    const a = (k / total) * 2 * Math.PI - Math.PI / 2
    return `${(12 + r * Math.cos(a)).toFixed(2)} ${(12 + r * Math.sin(a)).toFixed(2)}`
  }
  return (
    <svg viewBox="0 0 24 24" aria-hidden className={cn("size-5", className)}>
      {total === 1 ? (
        <circle cx="12" cy="12" r={r} className={done ? "fill-piece" : "fill-piece/20"} />
      ) : (
        Array.from({ length: total }, (_, k) => (
          <path
            key={k}
            d={`M12 12 L${at(k)} A${r} ${r} 0 ${total === 2 ? 1 : 0} 1 ${at(k + 1)} Z`}
            strokeWidth="1.25"
            className={cn("stroke-background transition-[fill]", k < done ? "fill-piece" : "fill-piece/20")}
          />
        ))
      )}
      <circle cx="12" cy="12" r={r} fill="none" strokeWidth="1.25" className="stroke-piece/40" />
    </svg>
  )
}

// Add a round: a pie cut in two, with a plus.
export function AddRoundIcon({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden className={className}>
      <path d="M17 7.6 A8 8 0 1 0 18.4 15" />
      <path d="M10.5 4 V12 H17" />
      <path d="M19 15 V22 M15.5 18.5 H22.5" strokeLinecap="square" />
    </svg>
  )
}

// Rounds of one application, and the operations on them. `stage` is the piece
// it's on, so a split stage knows whether its first round is already done.
export function useRounds(appId: string, stage: number, onChange?: () => Promise<unknown> | void) {
  const [list, setList] = useState<Interview[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [armed, setArmed] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const base = `/v1/applications/${encodeURIComponent(appId)}/rounds`

  async function fetchRounds() {
    const page = await api<{ data: Interview[] }>(base)
    const data = page.data || []
    setList(data)
    return data
  }
  const storedFor = (all: Interview[] | null, key: string) => (all ?? []).filter((r) => r.stage === key)

  async function run(request: () => Promise<unknown>) {
    if (busy) return
    setBusy(true)
    setArmed(null)
    setError(null)
    try {
      await request()
      await onChange?.()
      await fetchRounds()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Couldn't save the round")
    } finally {
      setBusy(false)
    }
  }
  // Going from one round to two splits the stage: its implied round is stored
  // first (done if the stage is reached), then the new one.
  const add = (key: string, piece: number) =>
    run(async () => {
      if (storedFor(list ?? (await fetchRounds()), key).length === 0) {
        const first = await api<Interview>(base, { method: "POST", body: { stage: key } })
        if (piece <= stage)
          await api(`/v1/rounds/${encodeURIComponent(first.id)}`, { method: "PATCH", body: { version: first.version, done: true } })
      }
      await api(base, { method: "POST", body: { stage: key } })
    })
  // One stored round, for the outline, which lists only stored ones. On a stage
  // already passed it is a round that happened, so it starts done.
  const addOne = (key: string, piece: number) => run(() => api(base, { method: "POST", body: { stage: key, done: piece < stage } }))
  const toggle = (r: Interview) =>
    run(() => api(`/v1/rounds/${encodeURIComponent(r.id)}`, { method: "PATCH", body: { version: r.version, done: !r.done_at } }))
  async function remove(key: string) {
    const stored = storedFor(list ?? (await fetchRounds().catch(() => [])), key)
    if (shownRounds(stored) <= 1) return
    const r = stored[stored.length - 1]
    if (hasDetails(r) && armed !== r.id) return setArmed(r.id)
    void run(() => api(`/v1/rounds/${encodeURIComponent(r.id)}?version=${r.version}`, { method: "DELETE" }))
  }
  // How many rounds are stored. A stage's implied round is not one you added.
  function summary() {
    if (!list) return "Loading…"
    if (!list.length) return "No rounds yet"
    return `${list.length} ${list.length === 1 ? "round" : "rounds"}`
  }

  return { list, busy, armed, error, fetchRounds, run, storedFor, add, addOne, toggle, remove, summary }
}

export type RoundsApi = ReturnType<typeof useRounds>

// Tasks of one application: the small things waiting on you, on a stage.
export function useTasks(appId: string, stage: number, onChange?: () => Promise<unknown> | void) {
  const [list, setList] = useState<Task[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const base = `/v1/applications/${encodeURIComponent(appId)}/tasks`

  async function fetchTasks() {
    const page = await api<{ data: Task[] }>(base)
    const data = page.data || []
    setList(data)
    return data
  }
  async function run(request: () => Promise<unknown>) {
    if (busy) return
    setBusy(true)
    setError(null)
    try {
      await request()
      await onChange?.()
      await fetchTasks()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Couldn't save the task")
    } finally {
      setBusy(false)
    }
  }
  const forStage = (key: string) => (list ?? []).filter((t) => t.stage === key)
  const add = (title: string, key = STAGE_STOPS[stage][0], roundId?: string) =>
    run(() => api(base, { method: "POST", body: roundId ? { round_id: roundId, title } : { stage: key, title } }))
  const toggle = (t: Task) =>
    run(() => api(`/v1/tasks/${encodeURIComponent(t.id)}`, { method: "PATCH", body: { version: t.version, done: !t.done_at } }))
  const remove = (t: Task) => run(() => api(`/v1/tasks/${encodeURIComponent(t.id)}?version=${t.version}`, { method: "DELETE" }))
  const rename = (t: Task, title: string) =>
    run(() => api(`/v1/tasks/${encodeURIComponent(t.id)}`, { method: "PATCH", body: { version: t.version, title } }))

  return { list, busy, error, fetchTasks, forStage, add, toggle, remove, rename }
}

export type TasksApi = ReturnType<typeof useTasks>

// A stage's tasks: a ticked box once they're all done, else an open one.
export function TaskIcon({ done, className }: { done: boolean; className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden className={cn("size-4", className)}>
      <rect x="4" y="4" width="16" height="16" rx="3.5" />
      {done && <path d="M8 12.5 L11 15.5 L16.5 9" strokeLinecap="square" />}
    </svg>
  )
}

const doneOf = (rounds: Interview[]) => rounds.filter((r) => r.done_at).length
// Clicking the pie fills the next wedge; once all are done it empties the last.
const nextToggle = (rounds: Interview[]) => rounds.find((r) => !r.done_at) ?? rounds[rounds.length - 1]

// A stage's tasks at a usable size: type and Enter (or Add) on top, then
// each task to tick off or delete.
export function TaskList({
  stageKey,
  name,
  tasks,
  api: t,
  autoFocus = true,
}: {
  stageKey: string
  name: string
  tasks: Task[]
  api: TasksApi
  autoFocus?: boolean
}) {
  const [title, setTitle] = useState("")
  function submit() {
    if (!title.trim()) return
    void t.add(title.trim(), stageKey).then(() => setTitle(""))
  }
  return (
    <div className="flex flex-col gap-2">
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          submit()
        }}
      >
        <Input
          autoFocus={autoFocus}
          data-task-input
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="What needs doing?"
          aria-label={`New ${name} task`}
          className="h-9 flex-1 text-sm"
        />
        <Button type="submit" size="sm" className="h-9" disabled={!title.trim() || t.busy}>
          <Plus /> Add
        </Button>
      </form>
      {tasks.length === 0 ? (
        <p className="px-1 text-[13px] text-muted-foreground">Nothing waiting on you at {name}.</p>
      ) : (
        <ul className="flex flex-col">
          {tasks.map((task) => (
            <li key={task.id} className="group flex min-h-9 items-center gap-2.5 rounded-lg px-1 hover:bg-muted/60">
              <Checkbox aria-label={`Done: ${task.title}`} checked={!!task.done_at} disabled={t.busy} onCheckedChange={() => t.toggle(task)} />
              <span className={cn("min-w-0 flex-1 text-sm break-words", task.done_at && "text-muted-foreground line-through")}>{task.title}</span>
              <Button
                variant="ghost"
                size="icon"
                className="size-7 text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
                aria-label={`Delete ${task.title}`}
                disabled={t.busy}
                onClick={() => t.remove(task)}
              >
                <X className="size-4" />
              </Button>
            </li>
          ))}
        </ul>
      )}
      {t.error && <p className="text-[12px] text-destructive">{t.error}</p>}
    </div>
  )
}

// One stage: its rounds as a pie (click to fill the next wedge) with how many
// there are, its tasks as a box with how many are open, then remove-last
// round (never below one) and add. Apply and Offer have no rounds, only tasks.
function RoundRow({
  name,
  current,
  selected,
  reached,
  noRounds,
  rounds,
  tasks,
  tasksOpen,
  extraOpen = 0,
  armed,
  busy,
  onSelect,
  onToggle,
  onRemove,
  onAdd,
  onTasks,
}: {
  name: string
  current: boolean
  selected: boolean
  reached: boolean
  noRounds: boolean
  rounds: Interview[]
  tasks?: Task[]
  tasksOpen: boolean
  // Open items that aren't stored tasks, such as unanswered form questions.
  extraOpen?: number
  armed: boolean
  busy: boolean
  onSelect: () => void
  onToggle: (r: Interview) => void
  onRemove: () => void
  onAdd: () => void
  onTasks?: () => void
}) {
  const open = (tasks?.filter((t) => !t.done_at).length ?? 0) + extraOpen
  return (
    <li className={cn("flex h-7 items-center gap-2 rounded-lg px-1.5", selected && "bg-muted")} onMouseEnter={onSelect}>
      <span className={cn("w-[5.5rem] shrink-0 truncate text-[13px]", current ? "font-semibold" : "text-muted-foreground")}>{name}</span>
      <span className="flex min-w-0 flex-1 items-center gap-1.5">
        {noRounds ? (
          // Holds the pie and count's width so the task box lines up.
          <span className="w-9" />
        ) : rounds.length === 0 ? (
          <span title="The stage itself; + splits it into rounds" className="flex">
            <RoundPie total={1} done={reached ? 1 : 0} />
          </span>
        ) : (
          <button
            type="button"
            aria-label={`${name}: ${rounds.length} rounds, ${doneOf(rounds)} done. ${nextToggle(rounds)?.done_at ? "Unmark" : "Mark"} the next one`}
            title={rounds.map((r, i) => `${r.done_at ? "✓" : "○"} ${r.kind || `Round ${i + 1}`}`).join("\n")}
            disabled={busy}
            onClick={() => {
              const r = nextToggle(rounds)
              if (r) onToggle(r)
            }}
            className="flex rounded-full outline-none hover:opacity-80 focus-visible:ring-2 focus-visible:ring-ring"
          >
            <RoundPie total={rounds.length} done={doneOf(rounds)} />
          </button>
        )}
        {!noRounds && <span className="w-2.5 text-[11px] tabular-nums text-muted-foreground">{shownRounds(rounds)}</span>}
        {onTasks && (
          <button
            type="button"
            aria-expanded={tasksOpen}
            aria-label={`${name} tasks: ${open} open`}
            title={tasks?.length ? tasks.map((t) => `${t.done_at ? "✓" : "○"} ${t.title}`).join("\n") : "Add a task"}
            onClick={onTasks}
            className={cn(
              "ml-1 flex h-5 items-center gap-1 rounded px-1 text-[11px] tabular-nums outline-none hover:bg-foreground/10 focus-visible:ring-2 focus-visible:ring-ring",
              open ? "text-foreground" : "text-muted-foreground/60",
              tasksOpen && "bg-foreground/10",
            )}
          >
            <TaskIcon done={!!tasks?.length && open === 0} className="size-3.5" />
            {open > 0 && open}
          </button>
        )}
      </span>
      {!noRounds && (
        <>
          <Button
            variant="ghost"
            size="icon"
            className={cn("size-6", armed ? "text-destructive hover:text-destructive" : "text-muted-foreground")}
            aria-label={armed ? `Confirm deleting the last ${name} round` : `Remove the last ${name} round`}
            disabled={shownRounds(rounds) <= 1 || busy}
            onClick={onRemove}
          >
            <Minus className="size-3.5" />
          </Button>
          <Button variant="ghost" size="icon" className="size-6 text-muted-foreground" aria-label={`Add a ${name} round`} disabled={busy} onClick={onAdd}>
            <Plus className="size-3.5" />
          </Button>
        </>
      )}
    </li>
  )
}

// Every stage, one row each: rounds and, given `tasks`, its tasks. `sel` is
// the row + and - keys act on (an index into STAGE_STOPS); `expanded` is the
// row whose tasks are open.
export function RoundsList({
  rounds,
  tasks,
  stage,
  sel,
  onSelect,
  expanded = null,
  onExpand,
  extraOpen,
  panel,
}: {
  rounds: RoundsApi
  tasks?: TasksApi
  stage: number
  sel: number
  onSelect: (i: number) => void
  expanded?: number | null
  onExpand?: (i: number | null) => void
  extraOpen?: (i: number) => number
  // What an expanded row shows; its tasks when not given.
  panel?: (i: number, key: string, name: string) => ReactNode
}) {
  const armedRound = rounds.list?.find((r) => r.id === rounds.armed)
  return (
    <>
      <ul className="flex flex-col gap-0.5">
        {STAGE_STOPS.map(([key, name], i) => {
          const stored = rounds.storedFor(rounds.list, key)
          const own = tasks?.forStage(key)
          // Without tasks there's nothing to show for Apply.
          if (i === 0 && !tasks) return null
          return (
            <Fragment key={key}>
              <RoundRow
                name={name}
                current={i === stage}
                selected={i === sel}
                reached={i <= stage}
                noRounds={i === 0 || i > ROUND_STAGES.length}
                rounds={stored}
                tasks={own}
                tasksOpen={expanded === i}
                extraOpen={extraOpen?.(i)}
                armed={!!rounds.armed && stored.some((r) => r.id === rounds.armed)}
                busy={rounds.busy || !rounds.list}
                onSelect={() => onSelect(i)}
                onToggle={rounds.toggle}
                onRemove={() => rounds.remove(key)}
                onAdd={() => rounds.add(key, i)}
                onTasks={tasks && onExpand ? () => onExpand(expanded === i ? null : i) : undefined}
              />
              {tasks && expanded === i && (
                <li className="px-1.5 pt-1 pb-3">
                  {panel ? panel(i, key, name) : <TaskList stageKey={key} name={name} tasks={own ?? []} api={tasks} />}
                </li>
              )}
            </Fragment>
          )
        })}
      </ul>
      {armedRound && (
        <p className="text-[12px] text-destructive">“{armedRound.kind || "This round"}” has details. Press − again to delete it.</p>
      )}
      {rounds.error && <p className="text-[12px] text-destructive">{rounds.error}</p>}
    </>
  )
}
