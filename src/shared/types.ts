// GitHub ユーザー情報
export interface GitHubUser {
  login: string;
  id: number;
  avatar_url: string;
  url: string;
  name: string | null;
  company: string | null;
  bio: string | null;
}

// プルリクエスト情報
export interface PullRequest {
  id: number;
  number: number;
  title: string;
  description: string;
  state: 'open' | 'closed' | 'draft';
  created_at: string;
  updated_at: string;
  merged_at: string | null;
  user: GitHubUser;
  head: {
    ref: string;
    sha: string;
    repo: {
      name: string;
      full_name: string;
    };
  };
  base: {
    ref: string;
    sha: string;
    repo: {
      name: string;
      full_name: string;
    };
  };
  labels: Array<{
    id: number;
    name: string;
    color: string;
  }>;
  assignees: GitHubUser[];
  review_comments: number;
  comments: number;
  additions: number;
  deletions: number;
  changed_files: number;
  draft: boolean;
  url: string;
  html_url: string;
  statuses_url: string;
  reviews_url: string;
  commits_url: string;
  comments_url: string;
}

// 通知情報
export interface Notification {
  id: string;
  repository: {
    id: number;
    name: string;
    full_name: string;
    owner: {
      login: string;
      avatar_url: string;
    };
  };
  subject: {
    title: string;
    url: string;
    latest_comment_url: string;
    type: 'PullRequest' | 'Issue' | 'Commit' | 'Release' | 'Discussion';
  };
  reason: string;
  unread: boolean;
  updated_at: string;
  last_read_at: string | null;
  url: string;
}

// 設定
export interface AppSettings {
  githubToken: string;
  refreshInterval: number; // ミリ秒
  enableNotifications: boolean;
  autoCheckOnStartup: boolean;
  theme: 'light' | 'dark' | 'system';
}

// API レスポンス
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

// フィルター条件
export interface PullRequestFilter {
  state?: 'open' | 'closed' | 'draft' | 'all';
  labels?: string[];
  assignees?: string[];
  authors?: string[];
  sortBy?: 'created' | 'updated' | 'comments';
  sortOrder?: 'asc' | 'desc';
}

// キャッシュデータ
export interface CacheData<T> {
  data: T;
  timestamp: number;
  ttl: number; // TTL in milliseconds
}
