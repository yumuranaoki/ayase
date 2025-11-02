import React, { useEffect, useState } from 'react';
import { useAppStore } from './store/appStore';
import { PullRequestsPage } from './pages/PullRequests';
import { NotificationsPage } from './pages/Notifications';
import { SettingsPage } from './pages/Settings';
import { Sidebar } from './components/Sidebar';
import './App.css';

type PageType = 'pullRequests' | 'notifications' | 'settings';

export const App: React.FC = () => {
  const [currentPage, setCurrentPage] = useState<PageType>('pullRequests');
  const { fetchSettings, settings } = useAppStore();

  useEffect(() => {
    // Initialize settings on app load
    fetchSettings();
  }, [fetchSettings]);

  const renderPage = () => {
    switch (currentPage) {
      case 'pullRequests':
        return <PullRequestsPage />;
      case 'notifications':
        return <NotificationsPage />;
      case 'settings':
        return <SettingsPage />;
      default:
        return <PullRequestsPage />;
    }
  };

  return (
    <div className="app-container">
      <Sidebar currentPage={currentPage} onPageChange={setCurrentPage} />
      <main className="main-content">
        {!settings?.githubToken ? (
          <div className="welcome-screen">
            <div className="welcome-content">
              <h1>GitHub トークンを設定してください</h1>
              <p>設定ページで GitHub Personal Access Token を入力してください</p>
              <button onClick={() => setCurrentPage('settings')} className="btn-primary">
                設定に移動
              </button>
            </div>
          </div>
        ) : (
          renderPage()
        )}
      </main>
    </div>
  );
};
