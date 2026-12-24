import type { Metadata } from "next"
import { LegalPage } from "@/components/LegalPage"
import { legalHtml } from "@/lib/legal-md"

export const metadata: Metadata = { title: "Terms", description: "The terms for using Hire Pursuit." }

export default function Page() {
  return <LegalPage html={legalHtml("terms")} />
}
