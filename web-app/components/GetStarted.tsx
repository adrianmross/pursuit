"use client"

import { useEffect, useState, useSyncExternalStore, type ReactNode } from "react"
import Link from "next/link"
import { ArrowRight, BookOpen, Bot, Download, Megaphone, Puzzle, RotateCcw, Sparkles, Terminal, X } from "lucide-react"
import { api, serverUrl } from "@adrianmross/appkit-ui"
import { useAnnouncement } from "@adrianmross/appkit-ui"
import { latest } from "@/lib/announcements"
import { useAuth } from "@adrianmross/appkit-ui"
import { setPref, type Pref } from "@adrianmross/appkit-ui"
import { usePref } from "@adrianmross/appkit-ui"
import type { Document, Page, StandingAnswer } from "@/lib/types"
import { Button } from "@adrianmross/appkit-ui/ui/button"
import { CommandBlock } from "@adrianmross/appkit-ui"
import { AgentArt, AllCleared, AnnouncementArt, ExtensionArt, ProfileArt, TerminalArt } from "@/components/Doodles"

const noop = () => () => {}
const HINTS: Pref[] = ["hintProfile", "hintAgent", "hintTerminal", "hintExtension"]

// "announcement" is the newest What's new item, dismissed on the account rather than per browser.
type Tip = { pref: Pref | "announcement"; icon: ReactNode; art: ReactNode; title: string; description?: ReactNode; action: ReactNode; footer?: ReactNode; stays?: boolean }

// One card in the start page feed, like Robinhood's news cards: icon, title,
// a line or two, and its action along the bottom.
function TipCard({ tip, depth, leaving, onDismiss }: { tip: Tip; depth: number; leaving: boolean; onDismiss: () => void }) {
  const d = Math.min(depth, 2)
  return (
    <div
      inert={depth > 0}
      aria-hidden={depth > 0}
      data-top={depth === 0 || undefined}
      style={{
        gridArea: "1 / 1",
        zIndex: 10 - depth,
        // The cards behind sit lower and narrower, so their bottom edges peek out under the top one.
        transform: leaving ? "translateX(105%) rotate(6deg)" : `translateY(${d * 10}px) scale(${1 - d * 0.04})`,
        opacity: leaving || depth > 2 ? 0 : 1,
      }}
      className="group/art relative flex h-32 origin-bottom flex-col gap-2.5 rounded-xl bg-card p-4 text-sm shadow-sm ring-1 ring-foreground/10 transition-[transform,opacity] duration-300 ease-out"
    >
      <Button size="icon-sm" variant="ghost" className="absolute top-2 right-2 text-muted-foreground" aria-label={`Dismiss ${tip.title}`} onClick={onDismiss}>
        <X />
      </Button>
      <div className="flex h-full gap-4">
        <div className="w-16 shrink-0 self-center">{tip.art}</div>
        <div className="flex min-w-0 flex-1 flex-col gap-2.5">
          <div className="flex items-center gap-2.5 pr-8">
            <p className="min-w-0 flex-1 truncate font-medium">{tip.title}</p>
            {tip.action}
          </div>
          {tip.footer ?? <p className="line-clamp-2 text-muted-foreground">{tip.description}</p>}
        </div>
      </div>
    </div>
  )
}

// What's left to set up: a résumé and email on file, an agent, the CLI and the
// extension. Each row is dismissed per browser.
export function GetStarted() {
  const { can } = useAuth()
  const server = useSyncExternalStore(noop, serverUrl, () => "")
  const profileOpen = usePref("hintProfile") === "on"
  const [missing, setMissing] = useState<string[]>([])
  const announcement = useAnnouncement(latest)
  const [leaving, setLeaving] = useState<string | null>(null)
  useEffect(() => {
    if (!profileOpen || !can("write")) return
    void Promise.all([api<Page<Document>>("/v1/documents"), api<Page<StandingAnswer>>("/v1/standing")])
      .then(([docs, standing]) => {
        const out = []
        if (!docs.data?.some((d) => d.kind === "base_resume")) out.push("a résumé")
        if (!standing.data?.some((s) => s.key === "email")) out.push("your contact details")
        setMissing(out)
      })
      .catch(() => {})
  }, [profileOpen, can])

  const prefs: Record<string, boolean> = {
    announcement: !!announcement.item,
    hintProfile: profileOpen,
    hintAgent: usePref("hintAgent") === "on",
    hintTerminal: usePref("hintTerminal") === "on",
    hintExtension: usePref("hintExtension") === "on",
  }
  const tips: Tip[] = [
    ...(announcement.item
      ? [
          {
            pref: "announcement" as const,
            icon: <Megaphone />,
            art: <AnnouncementArt />,
            title: announcement.item.title,
            description: announcement.item.body,
            action: (
              <Button size="sm" variant="outline" asChild>
                <a href={announcement.item.href}>
                  What&apos;s new <ArrowRight />
                </a>
              </Button>
            ),
          },
        ]
      : []),
    ...(missing.length
      ? [
          {
            pref: "hintProfile" as Pref,
            icon: <Sparkles />,
            art: <ProfileArt />,
            title: "Finish your profile",
            description: `Add ${missing.join(" and ")} so prepared applications fill themselves in.`,
            action: (
              <Button size="sm" variant="outline" asChild>
                <Link href={missing.includes("a résumé") ? "/profile" : "/profile/questions"}>
                  Set up <ArrowRight />
                </Link>
              </Button>
            ),
          },
        ]
      : []),
    {
      pref: "hintAgent",
      icon: <Bot />,
      art: <AgentArt />,
      title: "Connect an agent",
      description: "Copy one prompt into your coding agent. It installs the CLI and signs in with a code you type here.",
      action: (
        <Button size="sm" variant="outline" asChild>
          <Link href="/agents">
            Set up <ArrowRight />
          </Link>
        </Button>
      ),
    },
    {
      pref: "hintTerminal",
      stays: true,
      icon: <Terminal />,
      art: <TerminalArt />,
      title: "Use the terminal",
      // The command is the description: install it, then sign in to this server.
      footer: <CommandBlock command={`brew install adrianmross/tap/pursuit\npursuit auth login${server ? ` --server ${server}` : ""}`} />,
      action: (
        <Button variant="outline" size="sm" asChild>
          <a href="https://hirepursuit.app/docs" target="_blank" rel="noopener noreferrer">
            <BookOpen /> Docs
          </a>
        </Button>
      ),
    },
    {
      pref: "hintExtension",
      stays: true,
      icon: <Puzzle />,
      art: <ExtensionArt />,
      title: "Browser extension",
      description: "Save the posting you have open and autofill Greenhouse, Ashby, and Lever forms from this server.",
      action: (
        <Button variant="outline" size="sm" asChild>
          <a href="https://github.com/adrianmross/pursuit#browser-extension" target="_blank" rel="noopener noreferrer">
            <Download /> Get it
          </a>
        </Button>
      ),
    },
  ]
  const open = tips.filter((t) => prefs[t.pref])
  // A dismissed card that stays becomes a chip; clicking it brings the card back.
  const kept = tips.filter((t) => !prefs[t.pref] && t.stays)
  const gone = open.findIndex((t) => t.pref === leaving)
  // The top card flies off to the right first, and the rest move up under it.
  function dismiss(pref: Tip["pref"]) {
    setLeaving(pref)
    setTimeout(() => {
      if (pref === "announcement") announcement.dismiss()
      else setPref(pref, "off")
      setLeaving(null)
    }, 300)
  }

  return (
    <div className="flex flex-col gap-3">
      <h2 className="flex text-sm font-medium text-muted-foreground">
        Feed
        {open.length > 1 && <span className="ml-auto font-normal tabular-nums">{open.length - (leaving ? 1 : 0)} left</span>}
      </h2>
      {open.length > 0 ? (
        <div className="grid grid-cols-1 overflow-x-clip pb-5">
          {open.map((t, i) => (
            <TipCard key={t.pref} tip={t} depth={gone >= 0 && i > gone ? i - 1 : i} leaving={t.pref === leaving} onDismiss={() => dismiss(t.pref)} />
          ))}
        </div>
      ) : (
        <div className="flex flex-col items-center gap-1 py-4 text-center">
          <AllCleared />
          <p className="font-medium">Nothing more to see</p>
          <p className="text-sm text-muted-foreground">You&apos;re all set up.</p>
        </div>
      )}
      {(kept.length > 0 || !open.length) && (
        // Small muted buttons: each kept card brings itself back, and once the deck is empty, See them again brings them all.
        <div className={`-mt-1 flex flex-wrap gap-1 ${open.length ? "" : "justify-center"}`}>
          {kept.map((t) => (
            <Button key={t.pref} variant="ghost" size="sm" className="text-muted-foreground" onClick={() => setPref(t.pref as Pref, "on")}>
              {t.icon} {t.title}
            </Button>
          ))}
          {!open.length && (
            <Button variant="ghost" size="sm" className="text-muted-foreground" onClick={() => HINTS.forEach((p) => setPref(p, "on"))}>
              <RotateCcw /> See them again
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
