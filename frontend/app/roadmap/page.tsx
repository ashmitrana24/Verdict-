"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import { TopicProgress } from "@/lib/types";
import Link from "next/link";
import RoadmapGraph from "@/components/RoadmapGraph";

export default function RoadmapPage() {
  const [topics, setTopics] = useState<TopicProgress[]>([]);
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
        const data = await api.getRoadmap(handle);
        setTopics(data);
      } catch (err) {
        console.error("Failed to fetch roadmap:", err);
      } finally {
        setIsLoading(false);
      }
    };

    fetchData();
  }, [router]);

  if (isLoading) {
    return (
      <div className="flex min-h-[calc(100vh-64px)] items-center justify-center">
        <div className="h-12 w-12 animate-spin rounded-full border-4 border-primary border-t-transparent" />
      </div>
    );
  }

  const totalSolved = topics.reduce((acc, curr) => acc + curr.solvedCount, 0);
  const totalProblems = topics.reduce((acc, curr) => acc + curr.totalProblems, 0);

  return (
    <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
      {/* Summary Header */}
      <div className="mb-12 grid grid-cols-1 gap-8 md:grid-cols-3 md:items-end">
        <div className="md:col-span-2">
          <h1 className="text-3xl font-bold text-white sm:text-4xl">The CP Roadmap</h1>
          <p className="mt-2 text-foreground/60">
            A structured path through the most important topics in competitive programming.
          </p>
        </div>
        
        <div className="glass flex items-center justify-between rounded-3xl p-6 border-primary/20 bg-primary/5">
          <div>
            <span className="text-xs font-bold uppercase tracking-widest text-primary">Global Progress</span>
            <div className="mt-1 flex items-baseline gap-2">
              <span className="text-4xl font-black text-white">{totalSolved}</span>
              <span className="text-lg text-foreground/40">/ {totalProblems}</span>
            </div>
          </div>
          <div className="relative h-16 w-16">
            <svg className="h-full w-full" viewBox="0 0 36 36">
              <path
                className="stroke-background fill-none"
                strokeWidth="3"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
              <path
                className="stroke-primary fill-none"
                strokeWidth="3"
                strokeDasharray={`${(totalSolved / totalProblems) * 100}, 100`}
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
            </svg>
            <div className="absolute inset-0 flex items-center justify-center text-[10px] font-bold text-white">
              {Math.round((totalSolved / totalProblems) * 100)}%
            </div>
          </div>
        </div>
      </div>

      {/* Interactive Graph Section */}
      <div className="mb-16">
        <RoadmapGraph topics={topics} />
      </div>

      {/* Grid View */}
      <h2 className="text-2xl font-bold text-white mb-8">All Topics</h2>
      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {topics.map((tp) => (
          <Link
            key={tp.topic.slug}
            href={`/topics/${tp.topic.slug}`}
            className="group relative overflow-hidden rounded-3xl border border-border bg-surface p-6 transition-all hover:border-primary/50 hover:shadow-2xl hover:shadow-primary/5"
          >
            {/* Topic Icon & Name */}
            <div className="flex items-start justify-between">
              <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-background text-2xl group-hover:scale-110 transition-transform">
                {tp.topic.icon}
              </div>
              <div className="text-right">
                <span className="text-xs font-bold uppercase tracking-widest text-foreground/30">
                  {tp.solvedCount}/{tp.totalProblems} Solved
                </span>
              </div>
            </div>

            <div className="mt-4">
              <h3 className="text-lg font-bold text-white group-hover:text-primary transition-colors">
                {tp.topic.name}
              </h3>
              <p className="mt-1 line-clamp-2 text-sm text-foreground/50">
                {tp.topic.description}
              </p>
            </div>

            {/* Progress Bar */}
            <div className="mt-6">
              <div className="flex items-center justify-between text-xs font-bold">
                <span className="text-foreground/40">Progress</span>
                <span className="text-primary">{tp.percentage}%</span>
              </div>
              <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-background">
                <div
                  className="h-full bg-primary transition-all duration-1000"
                  style={{ width: `${tp.percentage}%` }}
                />
              </div>
            </div>

            {/* Decorative background number */}
            <span className="absolute -bottom-4 -right-4 text-8xl font-black text-white/[0.03] select-none group-hover:text-primary/[0.05] transition-colors">
              {tp.topic.order}
            </span>
          </Link>
        ))}
      </div>
    </div>
  );
}
