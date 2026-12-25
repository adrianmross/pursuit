"use client"

import { useEffect, useState } from "react"
import { cn } from "@adrianmross/appkit-ui"
import { Die, Sketch } from "@/components/Sketch"
import { Move } from "@/components/Doodles"

// A section is loading: two dice get picked up, thrown and rock to a stop, over and over.
// Nothing shows for a quick load, and what loaded never waits for the dice: they fade
// out over it, still rolling. The parent is `relative` and lays its content out below.
// For a button or a small status, use <Spinner />.
export function RollingDice({ show, className }: { show: boolean; className?: string }) {
  const [on, setOn] = useState(false)
  useEffect(() => {
    const t = setTimeout(() => setOn(show), show ? 250 : 400)
    return () => clearTimeout(t)
  }, [show])
  if (!show && !on) return null
  return (
    <div
      role={show ? "status" : undefined}
      aria-hidden={!show || undefined}
      className={cn("pointer-events-none flex justify-center py-6 transition-opacity duration-300", show && on ? "opacity-100" : "opacity-0", !show && "absolute inset-x-0 top-0 z-10", className)}
    >
      {show && <span className="sr-only">Loading</span>}
      <Sketch viewBox="0 0 200 84" roughness={2} className="w-36">
        <path d="M30 74 H170" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" opacity=".35" />
        {[
          { x: 124, pips: 6, wait: 0 },
          { x: 82, pips: 3, wait: 0.18 },
        ].map((d) => (
          <Move key={d.x} name="art-throw" t={2.6} wait={d.wait} ease="ease-in-out" count="infinite">
            <Move name="art-toss" t={2.6} wait={d.wait} count="infinite">
              <Move name="art-tumble" t={2.6} wait={d.wait} count="infinite">
                <Die x={d.x} y={58} size={28} pips={d.pips} />
              </Move>
            </Move>
          </Move>
        ))}
      </Sketch>
    </div>
  )
}
