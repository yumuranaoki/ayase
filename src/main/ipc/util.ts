import { ipcMain, shell } from 'electron';
import { IPC_CHANNELS } from '@shared/constants';
import { app } from 'electron';

export const setupUtilHandlers = () => {
  // Open URL in default browser
  ipcMain.handle(IPC_CHANNELS.OPEN_URL, async (event, url: string) => {
    try {
      if (!url) {
        throw new Error('URL cannot be empty');
      }

      await shell.openExternal(url);

      return {
        success: true,
        message: 'URL opened successfully'
      };
    } catch (error) {
      console.error('Error opening URL:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to open URL'
      };
    }
  });

  // Get App Version
  ipcMain.handle(IPC_CHANNELS.GET_APP_VERSION, async () => {
    try {
      const version = app.getVersion();

      return {
        success: true,
        data: {
          version
        }
      };
    } catch (error) {
      console.error('Error getting app version:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to get app version'
      };
    }
  });
};
