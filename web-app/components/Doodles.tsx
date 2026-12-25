// The small drawings around the app, in the error pages' hand-drawn style: plain strokes
// in currentColor with a touch of the brand gold and forest, roughened by <Sketch>.
//
// Where they go: a screen with nothing on it yet, nothing left on it, or nothing found.
// One to a screen, never beside someone's data. Each moves once as it arrives and then
// holds still; reduced motion shows it finished. Two sizes: a 64-unit spot, or a
// 200-unit scene on a board track.
import { Die, Sketch, Track } from "@/components/Sketch"

const ART_STROKE = { stroke: "currentColor", strokeWidth: 2.5, strokeLinecap: "round", strokeLinejoin: "round" } as const

// A résumé with a head-and-shoulders photo and a gold sparkle.
export function ProfileArt() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-full">
      <g {...ART_STROKE} transform="rotate(-6 32 34)">
        <path d="M16 8 H40 L50 18 V58 H16 Z" className="fill-background" />
        <path d="M40 8 V18 H50" />
        <circle cx="27" cy="25" r="5" />
        <path d="M19 38 C19 31 35 31 35 38" />
        <path d="M21 46 H45 M21 52 H38" />
      </g>
      <path d="M52 4 V14 M47 9 H57" stroke="var(--brand-gold)" strokeWidth="3" strokeLinecap="round" className="[transform-box:fill-box] [transform-origin:center] motion-safe:group-data-top/art:animate-[tour-pop_450ms_ease-out_250ms_both]" />
    </Sketch>
  )
}

// A pawn that's turned robot: two eyes and a gold-tipped antenna, on a forest base.
export function AgentArt() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-full">
      <g {...ART_STROKE}>
        <path d="M32 14 V7" />
        <path d="M24 34 C22 42 18 48 16 54 H48 C46 48 42 42 40 34" className="fill-background" />
        <rect x="20" y="14" width="24" height="20" rx="7" className="fill-background" />
        <path d="M14 54 H50" stroke="var(--brand-forest)" strokeWidth="5" />
      </g>
      <circle cx="32" cy="6" r="3.5" fill="var(--brand-gold)" />
      <g fill="currentColor" className="[transform-box:fill-box] [transform-origin:center] motion-safe:group-data-top/art:animate-[blink_700ms_ease-in-out_500ms]">
        <circle cx="27" cy="24" r="2.2" />
        <circle cx="37" cy="24" r="2.2" />
      </g>
    </Sketch>
  )
}

// A terminal window with a prompt and a blinking gold cursor.
export function TerminalArt() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-full">
      <g {...ART_STROKE} transform="rotate(4 32 32)">
        <rect x="6" y="12" width="52" height="40" rx="6" className="fill-background" />
        <path d="M6 22 H58" />
        <path d="M15 31 L22 37 L15 43" />
      </g>
      <g transform="rotate(4 32 32)">
        <circle cx="12" cy="17" r="1.6" fill="currentColor" />
        <circle cx="17.5" cy="17" r="1.6" fill="currentColor" />
        <path d="M27 43 H38" stroke="var(--brand-gold)" strokeWidth="3.5" strokeLinecap="round" className="motion-safe:animate-pulse" />
      </g>
    </Sketch>
  )
}

// A gold puzzle piece clicking into a browser window.
export function ExtensionArt() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-full">
      <g {...ART_STROKE}>
        <rect x="4" y="10" width="44" height="36" rx="5" className="fill-background" />
        <path d="M4 19 H48" />
        <g className="motion-safe:group-data-top/art:animate-[click-in_600ms_cubic-bezier(.3,1.4,.5,1)_250ms_both]">
          <path
            d="M28 30 H35 A4.5 4.5 0 1 1 44 30 H51 V37 A4.5 4.5 0 1 1 51 46 V54 H28 V46 A4.5 4.5 0 1 0 28 37 Z"
            fill="var(--brand-gold)"
            transform="rotate(10 40 42)"
          />
        </g>
      </g>
    </Sketch>
  )
}

// A megaphone with gold sound waves.
export function AnnouncementArt() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-full">
      <g {...ART_STROKE} transform="rotate(-8 32 34)">
        <path d="M10 26 H20 L40 14 V50 L20 38 H10 Z" className="fill-background" />
        <path d="M20 38 L24 54 H31 L28 41" className="fill-background" />
      </g>
      <path d="M47 24 C51 29 51 35 47 40" stroke="var(--brand-gold)" strokeWidth="3.5" strokeLinecap="round" fill="none" className="[transform-box:fill-box] [transform-origin:center] motion-safe:group-data-top/art:animate-[tour-pop_450ms_ease-out_250ms_both]" />
      <path d="M53 17 C60 26 60 38 53 47" stroke="var(--brand-gold)" strokeWidth="3.5" strokeLinecap="round" fill="none" className="[transform-box:fill-box] [transform-origin:center] motion-safe:group-data-top/art:animate-[tour-pop_450ms_ease-out_400ms_both]" />
    </Sketch>
  )
}

// The feed is empty: the cards squared up in a pile, a gold tick drawn on the
// top one, and a die rolling in to settle on six.
export function AllCleared() {
  return (
    <Sketch viewBox="0 0 200 104" roughness={2} className="w-48">
      <Track y={88} count={10} />
      <g strokeWidth="3" stroke="currentColor">
        <rect x="62" y="22" width="60" height="44" rx="6" transform="rotate(-8 92 44)" className="fill-background" />
        <rect x="66" y="18" width="60" height="44" rx="6" transform="rotate(4 96 40)" className="fill-background" />
        <rect x="64" y="16" width="60" height="44" rx="6" className="fill-background" />
      </g>
      <path d="M80 38 L91 48 L110 28" pathLength={1} stroke="var(--brand-gold)" strokeWidth="6" className="motion-safe:animate-[draw-tick_500ms_ease-out_250ms_both] [stroke-dasharray:1]" />
      <g className="motion-safe:animate-[roll-in_900ms_cubic-bezier(.3,1.4,.5,1)_500ms_both] [transform-box:fill-box] [transform-origin:center]">
        <Die x={160} y={70} size={22} tilt={12} pips={6} />
      </g>
    </Sketch>
  )
}

// A pawn: the person playing. Stands on `y`.
function Pawn({ x, y }: { x: number; y: number }) {
  return (
    <g {...ART_STROKE} strokeWidth={3} transform={`translate(${x} ${y})`}>
      <path d="M-5 -24 C-6 -14 -10 -9 -12 -3 H12 C10 -9 6 -14 5 -24 Z" className="fill-background" />
      <circle cx="0" cy="-32" r="9" className="fill-background" />
      <path d="M-14 0 H14" stroke="var(--brand-forest)" strokeWidth="5" />
    </g>
  )
}

// No applications yet: a pawn hops up to the first square and the die is thrown.
export function FirstMove() {
  return (
    <Sketch viewBox="0 0 200 84" roughness={2} className="w-48">
      <Track y={64} count={10} />
      <g className="motion-safe:animate-[hop_800ms_ease-in-out_both]">
        <Pawn x={29} y={61} />
      </g>
      <g className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[roll-in_900ms_cubic-bezier(.3,1.4,.5,1)_500ms_both]">
        <Die x={140} y={44} size={24} tilt={12} pips={6} />
      </g>
    </Sketch>
  )
}

// Adding an application: one more piece for the board.
export function NewPiece() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-16 shrink-0">
      <g className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[drop-in_600ms_cubic-bezier(.3,1.4,.5,1)_both]">
        <Pawn x={28} y={56} />
      </g>
      <path d="M50 12 V24 M44 18 H56" stroke="var(--brand-gold)" strokeWidth="3" strokeLinecap="round" className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[tour-pop_450ms_ease-out_400ms_both]" />
    </Sketch>
  )
}

// A search with no match: a magnifier slides along the track and stops at the missing square.
export function NoMatch() {
  return (
    <Sketch viewBox="0 0 200 84" roughness={2} className="w-48">
      <Track y={42} count={10} broken={[4]} />
      <g className="motion-safe:animate-[look_1000ms_ease-in-out_both]">
        <g {...ART_STROKE} strokeWidth={4}>
          <circle cx="89" cy="49" r="21" />
          <path d="M104 64 L118 78" strokeWidth="7" />
        </g>
        <path d="M76 45 C78 39 82 36 87 35" stroke="var(--brand-gold)" strokeWidth="3" strokeLinecap="round" />
      </g>
    </Sketch>
  )
}

// An empty archive: the game's box, and its lid coming down to rest on it.
export function PutAway() {
  return (
    <Sketch viewBox="0 0 200 84" roughness={2} className="w-48">
      <g {...ART_STROKE} strokeWidth={3}>
        <rect x="60" y="36" width="80" height="38" rx="3" className="fill-background" />
        <path d="M60 64 H140" stroke="var(--brand-forest)" strokeWidth="5" />
        <g className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[drop-in_700ms_cubic-bezier(.3,1.4,.5,1)_200ms_both]">
          <rect x="54" y="22" width="92" height="18" rx="3" className="fill-background" transform="rotate(-3 100 31)" />
        </g>
      </g>
    </Sketch>
  )
}

// No questions yet: a small deck, and the top card turning over to a question mark.
export function QuestionCard() {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-16">
      <g {...ART_STROKE}>
        <rect x="15" y="9" width="34" height="46" rx="5" className="fill-background" transform="rotate(-12 32 32)" />
        <g transform="rotate(5 32 32)">
          <g className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[tour-unfurl_400ms_ease-out_200ms_both]">
            <rect x="15" y="9" width="34" height="46" rx="5" className="fill-background" />
            <path d="M25.5 25 A6.5 6.5 0 1 1 34 31 C32 32 32 34 32 37" stroke="var(--brand-gold)" strokeWidth="4" />
            <circle cx="32" cy="45" r="2.6" fill="currentColor" stroke="none" />
          </g>
        </g>
      </g>
    </Sketch>
  )
}

// Where a file goes: a page settling into a tray. It lifts while a file is held over it.
export function FileTray({ lifted }: { lifted?: boolean }) {
  return (
    <Sketch viewBox="0 0 64 64" roughness={1.5} className="w-16">
      <g {...ART_STROKE}>
        <g className={`transition-transform duration-200 ease-out ${lifted ? "-translate-y-1.5" : ""}`}>
          <g className="[transform-box:fill-box] [transform-origin:center] motion-safe:animate-[drop-in_700ms_cubic-bezier(.3,1.4,.5,1)_150ms_both]">
            <g transform="rotate(-4 32 28)">
              <path d="M19 7 H38 L46 15 V49 H19 Z" className="fill-background" />
              <path d="M38 7 V15 H46" />
              <path d="M25 24 H40 M25 31 H36" />
            </g>
          </g>
        </g>
        <path d="M6 44 H20 L24 50 H40 L44 44 H58 V58 H6 Z" className="fill-background" />
        <path d="M12 58 H52" stroke="var(--brand-forest)" strokeWidth="4" />
      </g>
    </Sketch>
  )
}
