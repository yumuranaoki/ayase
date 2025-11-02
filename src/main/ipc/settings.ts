import { ipcMain } from 'electron';
import { IPC_CHANNELS, DEFAULT_SETTINGS } from '@shared/constants';
import { AppSettings } from '@shared/types';

// In-memory settings store (in a real app, this would be persistent storage)
let settings: AppSettings = {
  githubToken: '',
  ...DEFAULT_SETTINGS
};

export const setupSettingsHandlers = () => {
  // Get Settings
  ipcMain.handle(IPC_CHANNELS.GET_SETTINGS, async () => {
    try {
      return {
        success: true,
        data: settings
      };
    } catch (error) {
      console.error('Error getting settings:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to get settings'
      };
    }
  });

  // Update Settings
  ipcMain.handle(IPC_CHANNELS.UPDATE_SETTINGS, async (event, newSettings: Partial<AppSettings>) => {
    try {
      settings = {
        ...settings,
        ...newSettings
      };

      return {
        success: true,
        data: settings,
        message: 'Settings updated successfully'
      };
    } catch (error) {
      console.error('Error updating settings:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to update settings'
      };
    }
  });

  // Set GitHub Token
  ipcMain.handle(IPC_CHANNELS.SET_GITHUB_TOKEN, async (event, token: string) => {
    try {
      if (!token) {
        throw new Error('Token cannot be empty');
      }

      settings.githubToken = token;

      return {
        success: true,
        message: 'GitHub token set successfully'
      };
    } catch (error) {
      console.error('Error setting GitHub token:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to set GitHub token'
      };
    }
  });
};
