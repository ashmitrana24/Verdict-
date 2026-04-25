"use client";

import Link from "next/link";
import { useEffect, useState } from "react";

export default function Navbar() {
  const [handle, setHandle] = useState<string | null>(null);

  useEffect(() => {
    const stored = localStorage.getItem("cf_handle");
    if (stored) setHandle(stored);
  }, []);

  return (
    <nav className="sticky top-0 z-50 w-full border-b border-border bg-background/80 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
        <div className="flex items-center gap-8">
          <Link href="/" className="text-2xl font-bold tracking-tighter text-primary">
            VERDICT
          </Link>
          <div className="hidden items-center gap-6 md:flex">
            <Link href="/roadmap" className="text-sm font-medium text-foreground/70 transition-colors hover:text-primary">
              Roadmap
            </Link>
            {handle && (
              <Link href="/dashboard" className="text-sm font-medium text-foreground/70 transition-colors hover:text-primary">
                Dashboard
              </Link>
            )}
          </div>
        </div>

        <div className="flex items-center gap-4">
          {handle ? (
            <div className="flex items-center gap-3">
              <span className="text-sm font-medium text-foreground/60">
                CF: <span className="text-primary">{handle}</span>
              </span>
              <button
                onClick={() => {
                  localStorage.removeItem("cf_handle");
                  window.location.href = "/";
                }}
                className="text-xs font-medium text-error hover:underline"
              >
                Logout
              </button>
            </div>
          ) : (
            <Link
              href="/"
              className="rounded-full bg-primary px-4 py-2 text-sm font-semibold text-white transition-all hover:bg-primary-hover hover:shadow-lg hover:shadow-primary/20"
            >
              Get Started
            </Link>
          )}
        </div>
      </div>
    </nav>
  );
}
