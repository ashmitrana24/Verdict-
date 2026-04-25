"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { api } from "@/lib/api";
import { Problem, Topic } from "@/lib/types";
import Link from "next/link";

export default function TopicPage() {
  const { slug } = useParams();
  const [topic, setTopic] = useState<Topic | null>(null);
  const [problems, setProblems] = useState<Problem[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSyncing, setIsSyncing] = useState(false);
  const router = useRouter();

  const handle = typeof window !== "undefined" ? localStorage.getItem("cf_handle") : null;

  useEffect(() => {
    if (!handle) {
      router.push("/");
      return;
    }

    const fetchData = async () => {
      try {
        const data = await api.getTopicProblems(slug as string, handle);
        setTopic(data.topic);
        setProblems(data.problems);
      } catch (err) {
        console.error("Failed to fetch topic problems:", err);
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [slug, handle, router]);

  const syncProgress = async () => {
    if (!handle) return;
    setIsSyncing(true);
    try {
      await api.syncProgress(handle);
      const data = await api.getTopicProblems(slug as string, handle);
      setProblems(data.problems);
    } catch (err) {
      console.error("Sync failed:", err);
    } finally {
      setIsSyncing(false);
    }
  };

  if (isLoading || !topic) {
    return (
      <div className="flex min-h-[calc(100vh-64px)] items-center justify-center">
        <div className="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
      {/* Header */}
      <div className="mb-12 flex flex-col gap-6 md:flex-row md:items-end md:justify-between">
        <div className="flex-1">
          <Link href="/roadmap" className="text-sm font-bold uppercase tracking-widest text-primary hover:underline">
            ← Back to Roadmap
          </Link>
          <div className="mt-4 flex items-center gap-4">
            <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-surface text-4xl shadow-xl">
              {topic.icon}
            </div>
            <div>
              <h1 className="text-3xl font-bold text-white sm:text-4xl">{topic.name}</h1>
              <p className="mt-1 text-foreground/60">{topic.description}</p>
            </div>
          </div>
        </div>
        
        <button
          onClick={syncProgress}
          disabled={isSyncing}
          className="flex h-12 items-center gap-2 rounded-2xl bg-surface px-6 font-semibold text-white border border-border transition-all hover:bg-surface-hover disabled:opacity-50"
        >
          {isSyncing ? "Syncing..." : "Sync CF Progress"}
        </button>
      </div>

      {/* Problems Table */}
      <div className="overflow-hidden rounded-3xl border border-border bg-surface">
        <div className="overflow-x-auto">
          <table className="w-full text-left">
            <thead>
              <tr className="border-b border-border bg-background/50">
                <th className="px-6 py-4 text-xs font-bold uppercase tracking-widest text-foreground/40">Status</th>
                <th className="px-6 py-4 text-xs font-bold uppercase tracking-widest text-foreground/40">Problem</th>
                <th className="px-6 py-4 text-xs font-bold uppercase tracking-widest text-foreground/40 text-center">Rating</th>
                <th className="px-6 py-4 text-xs font-bold uppercase tracking-widest text-foreground/40">Difficulty</th>
                <th className="px-6 py-4 text-xs font-bold uppercase tracking-widest text-foreground/40">Tags</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {problems && problems.length > 0 ? (
                problems.map((p) => (
                <tr 
                  key={p.id} 
                  className={`group transition-colors hover:bg-white/[0.02] ${p.status === 'solved' ? 'bg-success/[0.02]' : ''}`}
                >
                  <td className="px-6 py-4">
                    <div className={`flex h-6 w-6 items-center justify-center rounded-full border-2 ${
                      p.status === 'solved' ? 'border-success bg-success text-white' : 
                      p.status === 'attempted' ? 'border-warning bg-warning/20 text-warning' : 
                      'border-border'
                    }`}>
                      {p.status === 'solved' && "✓"}
                      {p.status === 'attempted' && "!"}
                    </div>
                  </td>
                  <td className="px-6 py-4">
                    <a 
                      href={p.url} 
                      target="_blank" 
                      rel="noopener noreferrer"
                      className="text-base font-medium text-white hover:text-primary transition-colors"
                    >
                      {p.name}
                    </a>
                    <div className="text-xs text-foreground/30">{p.cfContestId}{p.cfIndex}</div>
                  </td>
                  <td className="px-6 py-4 text-center font-mono text-sm">
                    {p.rating || "N/A"}
                  </td>
                  <td className="px-6 py-4">
                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-bold uppercase tracking-widest ${
                      p.difficulty === 'easy' ? 'bg-success/10 text-success' :
                      p.difficulty === 'medium' ? 'bg-warning/10 text-warning' :
                      'bg-error/10 text-error'
                    }`}>
                      {p.difficulty}
                    </span>
                  </td>
                  <td className="px-6 py-4">
                    <div className="flex flex-wrap gap-2">
                      {p.tags.split(',').slice(0, 3).map((tag) => (
                        <span key={tag} className="text-[10px] font-bold uppercase tracking-widest text-foreground/30">
                          #{tag.trim()}
                        </span>
                      ))}
                    </div>
                  </td>
                </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-foreground/40 italic">
                    No problems found for this topic.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
