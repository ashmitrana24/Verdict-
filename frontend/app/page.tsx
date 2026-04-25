"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";

export default function Home() {
  const [handle, setHandle] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState("");
  const router = useRouter();

  useEffect(() => {
    const stored = localStorage.getItem("cf_handle");
    if (stored) router.push("/roadmap");
  }, [router]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!handle.trim()) return;

    setIsLoading(true);
    setError("");

    try {
      await api.linkHandle(handle);
      localStorage.setItem("cf_handle", handle);
      router.push("/roadmap");
    } catch (err: any) {
      setError(err.message || "Failed to link handle. Please check and try again.");
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="relative isolate flex min-h-[calc(100vh-64px)] flex-col items-center justify-center overflow-hidden py-24 sm:py-32">
      {/* Background Orbs */}
      <div className="absolute inset-0 -z-10 overflow-hidden">
        <div className="absolute left-[50%] top-0 h-[800px] w-[800px] -translate-x-[50%] rounded-full bg-primary/20 blur-[120px]" />
        <div className="absolute right-0 top-[20%] h-[400px] w-[400px] rounded-full bg-secondary/10 blur-[100px]" />
      </div>

      <div className="mx-auto max-w-7xl px-6 lg:px-8 text-center">
        <div className="mx-auto max-w-3xl">
          <div className="mb-8 flex justify-center">
            <div className="rounded-full bg-primary/10 px-3 py-1 text-sm font-semibold leading-6 text-primary ring-1 ring-inset ring-primary/20">
              New: CP-31 Sheet Integration
            </div>
          </div>
          <h1 className="text-4xl font-bold tracking-tight text-white sm:text-7xl">
            Master Competitive Programming with <span className="bg-gradient-to-r from-primary to-secondary bg-clip-text text-transparent">Verdict</span>
          </h1>
          <p className="mt-6 text-lg leading-8 text-foreground/60">
            A structured roadmap for Codeforces. Track your progress across curated topics, 
            analyze your weaknesses, and conquer the rating ladder.
          </p>

          <form onSubmit={handleSubmit} className="mt-10 flex flex-col items-center gap-4">
            <div className="flex w-full max-w-md flex-col items-start gap-2">
              <div className="relative w-full">
                <input
                  type="text"
                  placeholder="Enter your Codeforces handle"
                  value={handle}
                  onChange={(e) => setHandle(e.target.value)}
                  className="h-14 w-full rounded-2xl border border-border bg-surface px-6 text-lg transition-all focus:border-primary focus:outline-none focus:ring-4 focus:ring-primary/10"
                />
                <button
                  disabled={isLoading}
                  className="absolute right-2 top-2 h-10 rounded-xl bg-primary px-6 font-semibold text-white transition-all hover:bg-primary-hover disabled:opacity-50"
                >
                  {isLoading ? "Syncing..." : "Start Solving"}
                </button>
              </div>
              {error && <p className="ml-1 text-sm text-error">{error}</p>}
              <p className="ml-1 text-xs text-foreground/40">
                Enter your handle to sync solved problems automatically.
              </p>
            </div>
          </form>

          <div className="mt-16 grid grid-cols-1 gap-8 sm:grid-cols-3">
            {[
              { title: "Structured Roadmap", desc: "Follow a logical path from Beginner to Master." },
              { title: "Curated Sheets", desc: "Handpicked problems from TLE Eliminators and CP-31." },
              { title: "Auto-Sync", desc: "Link your handle and watch your progress update in real-time." },
            ].map((feature, i) => (
              <div key={i} className="glass rounded-3xl p-8 text-left transition-transform hover:-translate-y-1">
                <h3 className="text-lg font-bold text-white">{feature.title}</h3>
                <p className="mt-2 text-sm text-foreground/50">{feature.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
