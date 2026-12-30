import type { Metadata, Viewport } from "next";
import { cookies, headers } from "next/headers";
import { LangProvider } from "@/components/lang";
import "@fontsource-variable/mona-sans/wdth.css";
import "./globals.css";

export const metadata: Metadata = { title: { default: "SlipLedger", template: "%s, SlipLedger" }, description: "Buku kas dari slip, struk dan chat.", robots: "noindex" };
export const viewport: Viewport = { themeColor: "#1c5aa6", width: "device-width", initialScale: 1, viewportFit: "cover" };

export default async function Root({ children }: { children: React.ReactNode }) {
  // The chosen language, else the browser's.
  const chosen = (await cookies()).get("bahasa")?.value ?? (await headers()).get("accept-language") ?? "id";
  const lang = chosen.toLowerCase().startsWith("en") ? "en" : "id";
  return <html lang={lang}><body><LangProvider lang={lang}>{children}</LangProvider></body></html>;
}
