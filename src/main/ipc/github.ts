import { ipcMain } from 'electron';
import axios from 'axios';
import { IPC_CHANNELS, GITHUB_API_BASE_URL } from '@shared/constants';
import { PullRequest, Notification, ApiResponse } from '@shared/types';

// Store GitHub token
let githubToken: string | null = null;

const createGitHubAPI = (token: string) => {
  return axios.create({
    baseURL: GITHUB_API_BASE_URL,
    headers: {
      'Authorization': `token ${token}`,
      'Accept': 'application/vnd.github+json'
    }
  });
};

export const setupGitHubHandlers = () => {
  // Get Pull Requests
  ipcMain.handle(IPC_CHANNELS.GET_PULL_REQUESTS, async (event, token: string) => {
    try {
      if (!token) {
        throw new Error('GitHub token is not set');
      }

      const api = createGitHubAPI(token);
      githubToken = token;

      // Get user's pull requests (filtering by assignee and author)
      const response = await api.get<any[]>('/search/issues', {
        params: {
          q: 'is:pr (assignee:@me OR author:@me) sort:updated-desc',
          per_page: 100
        }
      });

      const pullRequests = response.data.items as unknown as PullRequest[];

      return {
        success: true,
        data: pullRequests
      } as ApiResponse<PullRequest[]>;
    } catch (error) {
      console.error('Error fetching pull requests:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to fetch pull requests'
      } as ApiResponse<PullRequest[]>;
    }
  });

  // Get Notifications
  ipcMain.handle(IPC_CHANNELS.GET_NOTIFICATIONS, async (event, token: string) => {
    try {
      if (!token) {
        throw new Error('GitHub token is not set');
      }

      const api = createGitHubAPI(token);
      githubToken = token;

      const response = await api.get<Notification[]>('/notifications', {
        params: {
          all: false,
          participating: false,
          per_page: 50
        }
      });

      return {
        success: true,
        data: response.data
      } as ApiResponse<Notification[]>;
    } catch (error) {
      console.error('Error fetching notifications:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to fetch notifications'
      } as ApiResponse<Notification[]>;
    }
  });

  // Get User Info
  ipcMain.handle(IPC_CHANNELS.GET_USER, async (event, token: string) => {
    try {
      if (!token) {
        throw new Error('GitHub token is not set');
      }

      const api = createGitHubAPI(token);

      const response = await api.get('/user');

      return {
        success: true,
        data: response.data
      };
    } catch (error) {
      console.error('Error fetching user info:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to fetch user info'
      };
    }
  });

  // Mark Notification as Read
  ipcMain.handle(
    IPC_CHANNELS.MARK_NOTIFICATION_AS_READ,
    async (event, token: string, notificationId: string) => {
      try {
        if (!token) {
          throw new Error('GitHub token is not set');
        }

        const api = createGitHubAPI(token);

        await api.patch(`/notifications/threads/${notificationId}`, {
          read: true
        });

        return {
          success: true,
          message: 'Notification marked as read'
        };
      } catch (error) {
        console.error('Error marking notification as read:', error);
        return {
          success: false,
          error: error instanceof Error ? error.message : 'Failed to mark notification as read'
        };
      }
    }
  );
};
