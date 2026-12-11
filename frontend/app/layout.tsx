import type { Metadata } from "next";
import "./globals.css";
import { Providers } from "./providers";
import AuthGate from "@/components/AuthGate";
import Navbar from "@/components/Navbar";

export const metadata: Metadata = {
  title: "SewaGear — Sewa Alat Outdoor",
  description: "Sewa tenda, carrier, kompor, dan perlengkapan outdoor lainnya dengan mudah.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="id">
      <body>
        <Providers>
          <a href="#main" className="skip-link">Lewati ke konten</a>
          <Navbar />
          <main id="main" className="mx-auto max-w-6xl px-4 py-5 md:py-8"><AuthGate>{children}</AuthGate></main>
          <footer className="py-10 text-center text-sm text-stone-600">© SewaGear — siap naik gunung kapan saja</footer>
        </Providers>
      </body>
    </html>
  );
}
