import { contextBridge, ipcRenderer } from 'electron';

// Expose a safe API to the renderer process
contextBridge.exposeInMainWorld('electron', {
  ipcRenderer: {
    invoke: (channel: string, ...args: any[]) => ipcRenderer.invoke(channel, ...args),
    on: (channel: string, func: Function) => ipcRenderer.on(channel, (event, ...args) => func(...args)),
    once: (channel: string, func: Function) => ipcRenderer.once(channel, (event, ...args) => func(...args)),
    send: (channel: string, ...args: any[]) => ipcRenderer.send(channel, ...args),
    removeListener: (channel: string, func: Function) => ipcRenderer.removeListener(channel, func as any)
  }
});

declare global {
  interface Window {
    electron: {
      ipcRenderer: {
        invoke: (channel: string, ...args: any[]) => Promise<any>;
        on: (channel: string, func: Function) => void;
        once: (channel: string, func: Function) => void;
        send: (channel: string, ...args: any[]) => void;
        removeListener: (channel: string, func: Function) => void;
      };
    };
  }
}
