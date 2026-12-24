import type { Metadata } from "next"
import { LegalPage } from "@/components/LegalPage"
import { legalHtml } from "@/lib/legal-md"

export const metadata: Metadata = { title: "Privacy", description: "What Hire Pursuit holds, why, and how to export or delete it." }

export default function Page() {
  return <LegalPage html={legalHtml("privacy")} />
}
