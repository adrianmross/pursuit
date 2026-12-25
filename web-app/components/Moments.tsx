"use client"

import type { ReactNode } from "react"
import { toast } from "sonner"
import { shown, statusPieces, type Application } from "@/lib/types"
import { Ring, Sketch, Track } from "@/components/Sketch"
import { ART_STROKE, Move, Pawn, RobotAtWork } from "@/components/Doodles"

// A change worth a drawing. Each plays once in a toast as the change lands, never on
// a page that is only showing the state it's already in.
export type Moment = { kind: "offer" | "rejected" | "ghosted" | "approved" | "archived" | "prepared" } | { kind: "walk"; from: number; to: number }

const stageOf = (app: Application) => Math.min(6, Math.max(0, app.stage ?? statusPieces(app.status)))

// What changed between two copies of one application, or null when it isn't worth a drawing.
export function momentOf(before: Application, after: Application): Moment | null {
  if (after.archived_at && !before.archived_at) return { kind: "archived" }
  const was = shown(before)
  const is = shown(after)
  if (is !== was) {
    if (is === "offer" || is === "rejected" || is === "ghosted" || is === "approved") return { kind: is }
    if (was === "preparing" && is === "awaiting_review") return { kind: "prepared" }
  }
  const from = stageOf(before)
  const to = stageOf(after)
  return to > from ? { kind: "walk", from, to } : null
}

export function playMoment(moment: Moment | null) {
  if (!moment) return
  const { art, text } = moment.kind === "walk" ? { art: <Walk from={moment.from} to={moment.to} />, text: "One step closer" } : SCENES[moment.kind]
  // One at a time: a newer moment takes the last one's place, and the new key plays it from the start.
  const key = Date.now()
  toast.custom(
    () => (
      <div key={key} className="ml-auto flex w-52 flex-col items-center gap-1 rounded-lg border bg-background p-3 text-foreground shadow-lg">
        {art}
        <p className="text-sm font-medium">{text}</p>
      </div>
    ),
    { id: "moment", duration: 4000 },
  )
}

function Scene({ children }: { children: ReactNode }) {
  return (
    <Sketch viewBox="0 0 240 150" roughness={2.5} className="w-full">
      <g {...ART_STROKE} strokeWidth={3}>
        {children}
      </g>
    </Sketch>
  )
}

const Board = () => (
  <g transform="translate(10 0)">
    <Track y={130} count={11} />
  </g>
)

// The pawn hops along the board, a hop per stage.
function Walk({ from, to }: { from: number; to: number }) {
  const hops = to - from
  return (
    <Scene>
      {Array.from({ length: 7 }, (_, i) => (
        <rect key={i} x={13 + i * 31} y="106" width="24" height="16" rx="3" fill={i === 6 ? "var(--brand-gold)" : i < to ? "currentColor" : "none"} />
      ))}
      <Move name="art-walk" t={hops * 0.45} wait={0.3} ease="linear" style={{ "--walk": `${-31 * hops}px` }}>
        <Move name="art-hop" t={0.45} wait={0.3} ease="ease-in-out" count={hops}>
          <Pawn x={25 + to * 31} y={103} scale={1.25} face="awake" />
        </Move>
      </Move>
    </Scene>
  )
}

const CONFETTI = [
  [30, 122, 14],
  [58, 125, -20],
  [150, 124, 30],
  [178, 121, -8],
  [205, 125, 18],
  [72, 120, 45],
]

const SCENES: Record<Exclude<Moment["kind"], "walk">, { art: ReactNode; text: string }> = {
  // The gold tail drops into the logo and finishes it.
  offer: {
    text: "You got the offer",
    art: (
      <Scene>
        <Board />
        <g strokeLinecap="butt">
          <Move name="art-turn" t={0.9} wait={0.55} ease="ease-in-out">
            <Ring cx={120} cy={52} r={28} />
          </Move>
          <Move name="art-drop" t={0.55} wait={0.05}>
            <path d="M92 52 V110" stroke="var(--brand-gold)" strokeWidth="15" />
          </Move>
        </g>
        {CONFETTI.map(([x, y, tilt], i) => (
          <g key={x} transform={`translate(${x} ${y}) rotate(${tilt})`}>
            <Move name="art-burst" t={0.8} wait={0.6 + i * 0.04} style={{ "--x": `${100 - x}px` }}>
              <rect x="-4" y="-4" width="8" height="8" rx="1.5" stroke="none" fill={i % 3 === 1 ? "var(--brand-forest)" : "var(--brand-gold)"} />
            </Move>
          </g>
        ))}
      </Scene>
    ),
  },
  // Knocked over, then back up.
  rejected: {
    text: "Back on your feet",
    art: (
      <Scene>
        <Board />
        <Move name="art-rise" t={1.3} wait={0.2} origin="50% 100%">
          <Pawn x={119} y={127} scale={1.25} face="awake" />
        </Move>
        <Move name="art-show" t={0.3} wait={1.3}>
          <path d="M146 74 l7 -7 M150 86 h10 M141 65 v-9" stroke="var(--brand-gold)" />
        </Move>
      </Scene>
    ),
  },
  ghosted: {
    text: "They've gone quiet",
    art: (
      <Scene>
        <Board />
        <Move name="art-lean" t={0.9} wait={1.1} ease="ease-in-out" origin="50% 100%">
          <Pawn x={76} y={127} scale={1.25} face="awake" />
        </Move>
        <g transform="translate(158 108)">
          <Move name="art-float" t={2} ease="ease-in-out">
            <path d="M-24 6 V-26 C-24 -60 24 -60 24 -26 V6 L16 -2 L8 7 L0 -1 L-8 7 L-16 -2 Z" className="fill-background" />
            <path d="M-8 -30 h.01 M8 -30 h.01 M0 -19 h.01" strokeWidth="6" />
          </Move>
        </g>
      </Scene>
    ),
  },
  approved: {
    text: "Approved",
    art: (
      <Scene>
        <g transform="translate(92 80) rotate(-4)">
          <rect x="-38" y="-46" width="76" height="92" rx="5" className="fill-background" />
          <path d="M-29 -32 H29 M-29 -22 H22" strokeWidth="2.5" />
        </g>
        <Move name="art-show" t={0.05} wait={0.9}>
          <path d="M76 92 L88 104 L110 76" stroke="var(--brand-gold)" strokeWidth="7" />
        </Move>
        <Move name="art-stamp" t={1.5} wait={0.1} ease="ease-in-out">
          <circle cx="168" cy="66" r="10" className="fill-background" />
          <path d="M163 76 L160 98 H176 L173 76 Z" className="fill-background" />
          <rect x="144" y="98" width="48" height="16" rx="4" className="fill-background" />
          <path d="M146 118 H190" stroke="var(--brand-forest)" strokeWidth="5" />
        </Move>
      </Scene>
    ),
  },
  archived: {
    text: "Put away",
    art: (
      <Scene>
        <g transform="translate(122 94)">
          <Move name="art-put-in" t={0.9} wait={0.1} ease="ease-in-out">
            <rect x="-23" y="-26" width="46" height="52" rx="5" className="fill-background" />
            <path d="M-14 -12 H14 M-14 -2 H7" strokeWidth="2.5" />
          </Move>
        </g>
        <rect x="84" y="88" width="76" height="40" rx="3" className="fill-background" />
        <path d="M85 118 H159" stroke="var(--brand-forest)" strokeWidth="5" />
        <Move name="art-lid" t={1.4} wait={0.1}>
          <rect x="78" y="72" width="88" height="18" rx="3" className="fill-background" />
        </Move>
      </Scene>
    ),
  },
  prepared: { text: "Ready for your review", art: <RobotAtWork done /> },
}
