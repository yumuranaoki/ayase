import create from 'zustand';
import { PullRequest, Notification, AppSettings } from '@shared/types';
import { apiService } from '../services/api';

interface AppState {
  // Data
  pullRequests: PullRequest[];
  notifications: Notification[];
  currentUser: any;
  settings: AppSettings | null;

  // Loading states
  isLoadingPRs: boolean;
  isLoadingNotifications: boolean;
  isLoadingSettings: boolean;

  // Error states
  prError: string | null;
  notificationError: string | null;
  settingsError: string | null;

  // Actions
  fetchPullRequests: () => Promise<void>;
  fetchNotifications: () => Promise<void>;
  fetchSettings: () => Promise<void>;
  setGithubToken: (token: string) => Promise<void>;
  updateSettings: (settings: Partial<AppSettings>) => Promise<void>;
  markNotificationAsRead: (notificationId: string) => Promise<void>;
  clearErrors: () => void;
}

export const useAppStore = create<AppState>((set, get) => ({
  // Initial state
  pullRequests: [],
  notifications: [],
  currentUser: null,
  settings: null,
  isLoadingPRs: false,
  isLoadingNotifications: false,
  isLoadingSettings: false,
  prError: null,
  notificationError: null,
  settingsError: null,

  // Actions
  fetchPullRequests: async () => {
    set({ isLoadingPRs: true, prError: null });
    try {
      const token = get().settings?.githubToken;
      if (!token) {
        throw new Error('GitHub token not set');
      }

      const response = await apiService.github.getPullRequests(token);
      if (response.success && response.data) {
        set({ pullRequests: response.data });
      } else {
        set({ prError: response.error || 'Failed to fetch pull requests' });
      }
    } catch (error) {
      set({ prError: error instanceof Error ? error.message : 'Unknown error' });
    } finally {
      set({ isLoadingPRs: false });
    }
  },

  fetchNotifications: async () => {
    set({ isLoadingNotifications: true, notificationError: null });
    try {
      const token = get().settings?.githubToken;
      if (!token) {
        throw new Error('GitHub token not set');
      }

      const response = await apiService.github.getNotifications(token);
      if (response.success && response.data) {
        set({ notifications: response.data });
      } else {
        set({ notificationError: response.error || 'Failed to fetch notifications' });
      }
    } catch (error) {
      set({ notificationError: error instanceof Error ? error.message : 'Unknown error' });
    } finally {
      set({ isLoadingNotifications: false });
    }
  },

  fetchSettings: async () => {
    set({ isLoadingSettings: true, settingsError: null });
    try {
      const response = await apiService.settings.getSettings();
      if (response.success && response.data) {
        set({ settings: response.data });
      } else {
        set({ settingsError: response.error || 'Failed to fetch settings' });
      }
    } catch (error) {
      set({ settingsError: error instanceof Error ? error.message : 'Unknown error' });
    } finally {
      set({ isLoadingSettings: false });
    }
  },

  setGithubToken: async (token: string) => {
    try {
      const response = await apiService.settings.setGithubToken(token);
      if (response.success) {
        // Update local settings
        const current = get().settings;
        if (current) {
          set({ settings: { ...current, githubToken: token } });
        }
      } else {
        throw new Error(response.error || 'Failed to set GitHub token');
      }
    } catch (error) {
      set({ settingsError: error instanceof Error ? error.message : 'Unknown error' });
      throw error;
    }
  },

  updateSettings: async (newSettings: Partial<AppSettings>) => {
    set({ isLoadingSettings: true, settingsError: null });
    try {
      const response = await apiService.settings.updateSettings(newSettings);
      if (response.success && response.data) {
        set({ settings: response.data });
      } else {
        set({ settingsError: response.error || 'Failed to update settings' });
      }
    } catch (error) {
      set({ settingsError: error instanceof Error ? error.message : 'Unknown error' });
    } finally {
      set({ isLoadingSettings: false });
    }
  },

  markNotificationAsRead: async (notificationId: string) => {
    try {
      const token = get().settings?.githubToken;
      if (!token) {
        throw new Error('GitHub token not set');
      }

      await apiService.github.markNotificationAsRead(token, notificationId);

      // Update local notifications
      set({
        notifications: get().notifications.map((n) =>
          n.id === notificationId ? { ...n, unread: false } : n
        )
      });
    } catch (error) {
      set({ notificationError: error instanceof Error ? error.message : 'Unknown error' });
    }
  },

  clearErrors: () => {
    set({
      prError: null,
      notificationError: null,
      settingsError: null
    });
  }
}));
