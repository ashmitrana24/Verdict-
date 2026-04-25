"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import { DashboardStats } from "@/lib/types";

export default function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  useEffect(() => {
    const handle = localStorage.getItem("cf_handle");
    if (!handle) {
      router.push("/");
      return;
    }

    const fetchData = async () => {
      try {
        const data = await api.getDashboard(handle);
        setStats(data);
      } catch (err) {
        console.error("Failed to fetch dashboard:", err);
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [router]);

  if (isLoading || !stats) {
    return (
      <div className="flex min-h-[calc(100vh-64px)] items-center justify-center">
        <div className="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
      {/* Profile Header */}
      <div className="mb-12 flex flex-col gap-8 md:flex-row md:items-center">
        <div className="relative">
          <div className="h-24 w-24 overflow-hidden rounded-3xl border-2 border-primary shadow-2xl shadow-primary/20">
            <img src={stats.cfAvatar || "https://codeforces.org/s/0/images/user-40.png"} alt={stats.cfHandle} className="h-full w-full object-cover" />
          </div>
          <div className="absolute -bottom-2 -right-2 rounded-xl bg-primary px-3 py-1 text-xs font-bold text-white shadow-lg">
            {stats.cfRating}
          </div>
        </div>
        
        <div>
          <h1 className="text-3xl font-bold text-white sm:text-4xl">{stats.cfHandle}</h1>
          <p className="mt-1 text-lg font-medium text-primary">
            {stats.cfRank} <span className="mx-2 text-foreground/20">|</span> 
            <span className="text-foreground/60">Max: {stats.maxRating} ({stats.maxRank})</span>
          </p>
        </div>

        <div className="ml-auto grid grid-cols-2 gap-4 sm:grid-cols-3">
          <StatCard label="Solved" value={stats.totalSolved} color="text-success" />
          <StatCard label="Total" value={stats.totalProblems} color="text-primary" />
          <StatCard label="Progress" value={`${Math.round((stats.totalSolved / stats.totalProblems) * 100)}%`} color="text-secondary" />
        </div>
      </div>

      <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
        {/* Topic Progress List */}
        <div className="lg:col-span-2 space-y-6">
          <h2 className="text-xl font-bold text-white">Topic Breakdown</h2>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            {stats.topicProgress.map((tp) => (
              <div key={tp.topic.slug} className="glass rounded-3xl p-5 transition-all hover:border-primary/30">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <span className="text-xl">{tp.topic.icon}</span>
                    <span className="font-bold text-white">{tp.topic.name}</span>
                  </div>
                  <span className="text-xs font-bold text-foreground/40">{tp.solvedCount}/{tp.totalProblems}</span>
                </div>
                <div className="mt-4 h-1.5 w-full overflow-hidden rounded-full bg-background">
                  <div 
                    className="h-full bg-primary transition-all duration-1000" 
                    style={{ width: `${tp.percentage}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Recent Activity */}
        <div className="space-y-6">
          <h2 className="text-xl font-bold text-white">Recent Activity</h2>
          <div className="space-y-3">
            {stats.recentSolves.length > 0 ? (
              stats.recentSolves.map((s) => (
                <div key={s.id} className="flex items-center gap-4 rounded-2xl bg-surface p-4 border border-border">
                  <div className="flex h-8 w-8 items-center justify-center rounded-full bg-success/20 text-success text-xs">
                    ✓
                  </div>
                  <div className="flex-1 overflow-hidden">
                    <p className="truncate text-sm font-medium text-white">{s.problem?.name}</p>
                    <p className="text-[10px] uppercase tracking-widest text-foreground/40">
                      {s.solvedAt ? new Date(s.solvedAt).toLocaleDateString() : "Recently"}
                    </p>
                  </div>
                </div>
              ))
            ) : (
              <p className="text-sm text-foreground/40 italic">No recent solves synced.</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function StatCard({ label, value, color }: { label: string; value: string | number; color: string }) {
  return (
    <div className="flex flex-col items-center justify-center rounded-2xl bg-surface p-4 border border-border min-w-[100px]">
      <span className="text-xs font-bold uppercase tracking-widest text-foreground/40">{label}</span>
      <span className={`mt-1 text-2xl font-black ${color}`}>{value}</span>
    </div>
  );
}
