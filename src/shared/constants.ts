// GitHub API エンドポイント
export const GITHUB_API_BASE_URL = 'https://api.github.com';

// デフォルト設定
export const DEFAULT_SETTINGS = {
  refreshInterval: 5 * 60 * 1000, // 5分
  enableNotifications: true,
  autoCheckOnStartup: true,
  theme: 'system' as const
};

// キャッシュ TTL
export const CACHE_TTL = {
  pullRequests: 3 * 60 * 1000, // 3分
  notifications: 60 * 1000, // 1分
  user: 30 * 60 * 1000 // 30分
};

// PR フィルター用定数
export const PR_STATES = {
  OPEN: 'open',
  CLOSED: 'closed',
  DRAFT: 'draft'
};

// 通知タイプ
export const NOTIFICATION_TYPES = {
  PULL_REQUEST: 'PullRequest',
  ISSUE: 'Issue',
  COMMIT: 'Commit',
  RELEASE: 'Release',
  DISCUSSION: 'Discussion'
};

// IPC チャネル名
export const IPC_CHANNELS = {
  // GitHub API
  GET_PULL_REQUESTS: 'github:getPullRequests',
  GET_NOTIFICATIONS: 'github:getNotifications',
  GET_USER: 'github:getUser',
  MARK_NOTIFICATION_AS_READ: 'github:markNotificationAsRead',

  // 設定
  GET_SETTINGS: 'settings:get',
  UPDATE_SETTINGS: 'settings:update',
  SET_GITHUB_TOKEN: 'settings:setGithubToken',

  // その他
  OPEN_URL: 'util:openUrl',
  GET_APP_VERSION: 'util:getAppVersion'
};

// UI定数
export const UI_CONFIG = {
  SIDEBAR_WIDTH: 250,
  NOTIFICATION_BADGE_SIZE: 20,
  PR_CARD_HEIGHT: 120,
  REFRESH_BUTTON_DEBOUNCE: 1000 // 1秒
};
