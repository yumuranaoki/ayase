import { BrowserWindow, Menu, shell, app } from 'electron';

export const createMenu = (mainWindow: BrowserWindow) => {
  const template: any = [
    {
      label: 'Ayase',
      submenu: [
        { role: 'about', label: 'Ayaseについて' },
        { type: 'separator' },
        { role: 'hide', label: 'Ayaseを非表示' },
        { role: 'hideOthers', label: 'ほかを非表示' },
        { role: 'unhide', label: 'すべてを表示' },
        { type: 'separator' },
        { role: 'quit', label: 'Ayaseを終了' }
      ]
    },
    {
      label: '編集',
      submenu: [
        { role: 'undo' },
        { role: 'redo' },
        { type: 'separator' },
        { role: 'cut' },
        { role: 'copy' },
        { role: 'paste' }
      ]
    },
    {
      label: '表示',
      submenu: [
        { role: 'reload', label: '再読み込み' },
        { role: 'forceReload', label: 'キャッシュを削除して再読み込み' },
        { role: 'toggleDevTools', label: '開発者ツール' },
        { type: 'separator' },
        { role: 'resetZoom', label: 'ズームをリセット' },
        { role: 'zoomIn', label: 'ズームイン' },
        { role: 'zoomOut', label: 'ズームアウト' },
        { type: 'separator' },
        { role: 'togglefullscreen', label: 'フルスクリーン' }
      ]
    },
    {
      label: 'ウィンドウ',
      submenu: [
        { role: 'minimize', label: '最小化' },
        { role: 'zoom', label: 'ズーム' },
        { type: 'separator' },
        { role: 'front', label: 'すべてを手前に' }
      ]
    },
    {
      label: 'ヘルプ',
      submenu: [
        {
          label: 'GitHub リポジトリ',
          click: () => {
            shell.openExternal('https://github.com/yumuranaoki/ayase');
          }
        },
        {
          label: 'Issues を報告',
          click: () => {
            shell.openExternal('https://github.com/yumuranaoki/ayase/issues');
          }
        }
      ]
    }
  ];

  const menu = Menu.buildFromTemplate(template);
  Menu.setApplicationMenu(menu);
};
