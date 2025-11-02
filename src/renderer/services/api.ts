import { IPC_CHANNELS } from '@shared/constants';
import { PullRequest, Notification, AppSettings, ApiResponse } from '@shared/types';

// Safely access electron API
const getElectronAPI = () => {
  if (typeof window !== 'undefined' && window.electron) {
    return window.electron;
  }
  throw new Error('Electron API not available');
};

export const apiService = {
  // GitHub API calls
  github: {
    getPullRequests: async (token: string): Promise<ApiResponse<PullRequest[]>> => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.GET_PULL_REQUESTS, token);
    },

    getNotifications: async (token: string): Promise<ApiResponse<Notification[]>> => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.GET_NOTIFICATIONS, token);
    },

    getUser: async (token: string) => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.GET_USER, token);
    },

    markNotificationAsRead: async (token: string, notificationId: string) => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(
        IPC_CHANNELS.MARK_NOTIFICATION_AS_READ,
        token,
        notificationId
      );
    }
  },

  // Settings calls
  settings: {
    getSettings: async (): Promise<ApiResponse<AppSettings>> => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.GET_SETTINGS);
    },

    updateSettings: async (settings: Partial<AppSettings>): Promise<ApiResponse<AppSettings>> => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.UPDATE_SETTINGS, settings);
    },

    setGithubToken: async (token: string) => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.SET_GITHUB_TOKEN, token);
    }
  },

  // Utility calls
  util: {
    openUrl: async (url: string) => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.OPEN_URL, url);
    },

    getAppVersion: async () => {
      const api = getElectronAPI();
      return api.ipcRenderer.invoke(IPC_CHANNELS.GET_APP_VERSION);
    }
  }
};
