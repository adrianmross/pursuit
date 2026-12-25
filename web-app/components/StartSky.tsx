"use client"

import { useSyncExternalStore } from "react"
import { Sky } from "@/components/Doodles"

const noop = () => () => {}
const isNight = () => {
  const h = new Date().getHours()
  return h >= 21 || h < 6
}

// The start page's sky, by the visitor's own clock. The server can't know it, so the box holds its place until the browser does.
export function StartSky() {
  const night = useSyncExternalStore<boolean | null>(noop, isNight, () => null)
  return <div className="aspect-[208/122] w-44">{night !== null && <Sky night={night} />}</div>
}
