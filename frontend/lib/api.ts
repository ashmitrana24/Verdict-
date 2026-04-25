import { DashboardStats, Problem, TopicProgress, UserHandle } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";

export const api = {
  async linkHandle(handle: string): Promise<UserHandle> {
    const res = await fetch(`${API_BASE}/handle`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ handle }),
    });
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    return data.user;
  },

  async getRoadmap(handle?: string): Promise<TopicProgress[]> {
    const url = new URL(`${API_BASE}/roadmap`);
    if (handle) url.searchParams.append("handle", handle);
    const res = await fetch(url.toString());
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    return data.topics;
  },

  async getTopicProblems(slug: string, handle?: string): Promise<{ topic: any; problems: Problem[] }> {
    const url = new URL(`${API_BASE}/topics/${slug}`);
    if (handle) url.searchParams.append("handle", handle);
    const res = await fetch(url.toString());
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  },

  async syncProgress(handle: string): Promise<void> {
    const res = await fetch(`${API_BASE}/progress/sync`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ handle }),
    });
    if (!res.ok) throw new Error(await res.text());
  },

  async getDashboard(handle: string): Promise<DashboardStats> {
    const res = await fetch(`${API_BASE}/dashboard?handle=${handle}`);
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  },
};
