import React, { useState } from 'react';
import { useAppStore } from '../store/appStore';
import './Pages.css';

export const SettingsPage: React.FC = () => {
  const { settings, setGithubToken, updateSettings, isLoadingSettings, settingsError } =
    useAppStore();
  const [token, setToken] = useState(settings?.githubToken || '');
  const [showToken, setShowToken] = useState(false);
  const [saveMessage, setSaveMessage] = useState('');

  const handleTokenChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setToken(e.target.value);
    setSaveMessage('');
  };

  const handleSaveToken = async () => {
    if (!token.trim()) {
      alert('トークンを入力してください');
      return;
    }

    try {
      await setGithubToken(token);
      setSaveMessage('トークンを保存しました');
      setTimeout(() => setSaveMessage(''), 3000);
    } catch (error) {
      console.error('Error saving token:', error);
    }
  };

  const handleRefreshIntervalChange = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    const interval = parseInt(e.target.value);
    await updateSettings({ refreshInterval: interval });
  };

  const handleNotificationsChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    await updateSettings({ enableNotifications: e.target.checked });
  };

  const handleThemeChange = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    await updateSettings({ theme: e.target.value as 'light' | 'dark' | 'system' });
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <h1>設定</h1>
      </div>

      {settingsError && <div className="error-message">{settingsError}</div>}

      <div className="settings-form">
        <div className="form-section">
          <h2>GitHub トークン</h2>
          <p className="section-description">
            GitHub Personal Access Token を入力してください。
            <a
              href="https://github.com/settings/tokens"
              target="_blank"
              rel="noopener noreferrer"
            >
              トークン管理ページ
            </a>
          </p>

          <div className="form-group">
            <label htmlFor="github-token">Personal Access Token</label>
            <div className="token-input-wrapper">
              <input
                id="github-token"
                type={showToken ? 'text' : 'password'}
                value={token}
                onChange={handleTokenChange}
                placeholder="ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
                className="form-input"
              />
              <button
                className="btn-toggle"
                onClick={() => setShowToken(!showToken)}
                title={showToken ? '隠す' : '表示'}
              >
                {showToken ? '隠す' : '表示'}
              </button>
            </div>
            <button className="btn-save" onClick={handleSaveToken} disabled={isLoadingSettings}>
              {isLoadingSettings ? '保存中...' : '保存'}
            </button>
            {saveMessage && <p className="success-message">{saveMessage}</p>}
          </div>
        </div>

        <div className="form-section">
          <h2>アプリケーション設定</h2>

          <div className="form-group">
            <label htmlFor="refresh-interval">更新間隔</label>
            <select
              id="refresh-interval"
              value={settings?.refreshInterval || 300000}
              onChange={handleRefreshIntervalChange}
              className="form-input"
            >
              <option value={60000}>1分</option>
              <option value={300000}>5分</option>
              <option value={600000}>10分</option>
              <option value={1800000}>30分</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="notifications">
              <input
                id="notifications"
                type="checkbox"
                checked={settings?.enableNotifications || false}
                onChange={handleNotificationsChange}
              />
              通知を有効にする
            </label>
          </div>

          <div className="form-group">
            <label htmlFor="theme">テーマ</label>
            <select
              id="theme"
              value={settings?.theme || 'system'}
              onChange={handleThemeChange}
              className="form-input"
            >
              <option value="system">システム</option>
              <option value="light">ライト</option>
              <option value="dark">ダーク</option>
            </select>
          </div>
        </div>

        <div className="form-section info">
          <h3>ℹ️ 情報</h3>
          <p>バージョン: v0.1.0</p>
          <p>
            詳細は
            <a
              href="https://github.com/yumuranaoki/ayase"
              target="_blank"
              rel="noopener noreferrer"
            >
              GitHub リポジトリ
            </a>
            をご覧ください。
          </p>
        </div>
      </div>
    </div>
  );
};
