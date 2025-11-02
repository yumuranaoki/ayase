import React from 'react';
import { Notification } from '@shared/types';
import { useAppStore } from '../store/appStore';
import { apiService } from '../services/api';
import './NotificationCard.css';

interface NotificationCardProps {
  notification: Notification;
}

export const NotificationCard: React.FC<NotificationCardProps> = ({ notification }) => {
  const { markNotificationAsRead, settings } = useAppStore();

  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'PullRequest':
        return '📋';
      case 'Issue':
        return '📌';
      case 'Commit':
        return '📝';
      case 'Release':
        return '📦';
      case 'Discussion':
        return '💬';
      default:
        return '📧';
    }
  };

  const getReasonBadgeColor = (reason: string) => {
    switch (reason) {
      case 'assign':
        return '#6f42c1';
      case 'author':
        return '#0066cc';
      case 'comment':
        return '#0099ff';
      case 'mention':
        return '#ff6600';
      case 'review_requested':
        return '#dd33aa';
      case 'security_alert':
        return '#ff0000';
      case 'state_change':
        return '#00aa00';
      case 'subscribed':
        return '#6699cc';
      default:
        return '#666666';
    }
  };

  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMins / 60);
    const diffDays = Math.floor(diffHours / 24);

    if (diffMins < 1) return '今';
    if (diffMins < 60) return `${diffMins}分前`;
    if (diffHours < 24) return `${diffHours}時間前`;
    if (diffDays < 7) return `${diffDays}日前`;
    return date.toLocaleDateString('ja-JP');
  };

  const handleMarkAsRead = async (e: React.MouseEvent) => {
    e.stopPropagation();
    if (notification.unread) {
      await markNotificationAsRead(notification.id);
    }
  };

  const handleOpenInBrowser = () => {
    apiService.util.openUrl(notification.url);
  };

  return (
    <div className={`notification-card ${notification.unread ? 'unread' : 'read'}`}>
      <div className="notification-header">
        <div className="notification-title-section">
          <span className="notification-type-icon">{getTypeIcon(notification.subject.type)}</span>
          <h4 className="notification-title">{notification.subject.title}</h4>
        </div>
        <div className="notification-actions">
          {notification.unread && (
            <button
              className="btn-mark-read"
              onClick={handleMarkAsRead}
              title="既読にする"
              aria-label="Mark as read"
            >
              ✓
            </button>
          )}
          <button
            className="btn-open-notification"
            onClick={handleOpenInBrowser}
            title="ブラウザで開く"
          >
            🔗
          </button>
        </div>
      </div>

      <div className="notification-body">
        <div className="notification-repo">
          <strong>{notification.repository.full_name}</strong>
        </div>

        <div className="notification-meta">
          <span
            className="notification-reason"
            style={{ backgroundColor: getReasonBadgeColor(notification.reason) }}
          >
            {notification.reason}
          </span>
          <span className="notification-time">{formatDate(notification.updated_at)}</span>
        </div>
      </div>
    </div>
  );
};
