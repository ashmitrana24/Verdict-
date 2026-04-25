export interface Topic {
  id: number;
  name: string;
  slug: string;
  description: string;
  icon: string;
  order: number;
  color: string;
  parentId?: number;
  positionX: number;
  positionY: number;
}

export interface Problem {
  id: number;
  cfContestId: number;
  cfIndex: string;
  name: string;
  rating: number;
  tags: string;
  topicId: number;
  url: string;
  order: number;
  solvedCount: number;
  difficulty: string;
  status?: "solved" | "attempted" | "todo";
  userVerdict?: string;
}

export interface TopicProgress {
  topic: Topic;
  totalProblems: number;
  solvedCount: number;
  percentage: number;
}

export interface UserHandle {
  id: number;
  cfHandle: string;
  cfRating: number;
  cfRank: string;
  cfAvatar: string;
  maxRating: number;
  maxRank: string;
}

export interface DashboardStats {
  cfHandle: string;
  cfRating: number;
  cfRank: string;
  cfAvatar: string;
  maxRating: number;
  maxRank: string;
  totalSolved: number;
  totalProblems: number;
  topicProgress: TopicProgress[];
  recentSolves: UserSubmission[];
  heatmapData: Record<string, number>;
}

export interface UserSubmission {
  id: number;
  cfHandle: string;
  problemId: number;
  status: string;
  verdict: string;
  language: string;
  solvedAt?: string;
  problem?: Problem;
}
