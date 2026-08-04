import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

const inter = Inter({ subsets: ["latin"], display: "swap" });

export const metadata: Metadata = {
  title: "FuelIQ — CNG Queue Intelligence for Delhi NCR",
  description:
    "Find the fastest CNG station near you. FuelIQ predicts total trip time — drive time, queue wait, and fill time — so you always choose the smartest stop.",
  keywords: ["CNG station", "Delhi NCR", "Gurgaon", "queue time", "FuelIQ"],
  authors: [{ name: "FuelIQ" }],
  robots: "index, follow",
  openGraph: {
    title: "FuelIQ — CNG Queue Intelligence",
    description: "Real-time CNG queue predictions for Delhi NCR drivers.",
    type: "website",
    locale: "en_IN",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={inter.className}>{children}</body>
    </html>
  );
}
