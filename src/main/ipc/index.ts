import { ipcMain } from 'electron';
import { setupGitHubHandlers } from './github';
import { setupSettingsHandlers } from './settings';
import { setupUtilHandlers } from './util';

export const setupIPCHandlers = () => {
  setupGitHubHandlers();
  setupSettingsHandlers();
  setupUtilHandlers();

  console.log('IPC handlers setup complete');
};
