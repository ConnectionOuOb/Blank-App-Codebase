import type { Metadata } from "next";
import { Fira_Code, Fira_Sans, Noto_Sans_TC } from "next/font/google";
import "./globals.css";

const sans = Fira_Sans({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  display: "swap",
  variable: "--font-sans-loaded",
});

const noto = Noto_Sans_TC({
  subsets: ["latin"],
  weight: ["400", "500", "700"],
  display: "swap",
  variable: "--font-noto-loaded",
});

const mono = Fira_Code({
  subsets: ["latin"],
  weight: ["400", "600"],
  display: "swap",
  variable: "--font-mono-loaded",
});

export const metadata: Metadata = {
  title: "Blank App",
  description: "Go API, Rust compute, and a Next.js three.js field viewer.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className={`${sans.variable} ${noto.variable} ${mono.variable}`}>{children}</body>
    </html>
  );
}
