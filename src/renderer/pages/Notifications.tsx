import React, { useEffect } from 'react';
import { useAppStore } from '../store/appStore';
import { NotificationCard } from '../components/NotificationCard';
import './Pages.css';

export const NotificationsPage: React.FC = () => {
  const {
    notifications,
    isLoadingNotifications,
    notificationError,
    fetchNotifications,
    settings
  } = useAppStore();

  useEffect(() => {
    if (settings?.githubToken && notifications.length === 0) {
      fetchNotifications();
    }
  }, [settings?.githubToken, fetchNotifications, notifications.length]);

  const unreadNotifications = notifications.filter((n) => n.unread);
  const readNotifications = notifications.filter((n) => !n.unread);

  return (
    <div className="page-container">
      <div className="page-header">
        <h1>通知</h1>
        <div className="page-controls">
          <button
            className="btn-refresh"
            onClick={() => fetchNotifications()}
            disabled={isLoadingNotifications}
          >
            {isLoadingNotifications ? '更新中...' : '更新'}
          </button>
        </div>
      </div>

      {notificationError && <div className="error-message">{notificationError}</div>}

      <div className="notification-list">
        {isLoadingNotifications && notifications.length === 0 ? (
          <div className="loading">読み込み中...</div>
        ) : notifications.length === 0 ? (
          <div className="empty-state">
            <p>通知がありません</p>
          </div>
        ) : (
          <>
            {unreadNotifications.length > 0 && (
              <div className="notification-section">
                <h2 className="section-title">未読 ({unreadNotifications.length})</h2>
                <div className="notification-items">
                  {unreadNotifications.map((notification) => (
                    <NotificationCard key={notification.id} notification={notification} />
                  ))}
                </div>
              </div>
            )}

            {readNotifications.length > 0 && (
              <div className="notification-section">
                <h2 className="section-title">既読</h2>
                <div className="notification-items">
                  {readNotifications.map((notification) => (
                    <NotificationCard key={notification.id} notification={notification} />
                  ))}
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
};
