import React from 'react';
import { PullRequest } from '@shared/types';
import { apiService } from '../services/api';
import './PRCard.css';

interface PRCardProps {
  pr: PullRequest;
}

export const PRCard: React.FC<PRCardProps> = ({ pr }) => {
  const statusColor = pr.draft ? '#ffc400' : pr.state === 'open' ? '#28a745' : '#6a737d';
  const statusLabel = pr.draft ? 'Draft' : pr.state === 'open' ? 'Open' : 'Closed';

  const handleOpenInBrowser = () => {
    apiService.util.openUrl(pr.html_url);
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

  return (
    <div className="pr-card">
      <div className="pr-header">
        <div className="pr-title-section">
          <span className="pr-status" style={{ borderColor: statusColor }}>
            {statusLabel}
          </span>
          <h3 className="pr-title">{pr.title}</h3>
        </div>
        <button className="pr-open-btn" onClick={handleOpenInBrowser} title="GitHub で開く">
          🔗
        </button>
      </div>

      <div className="pr-info">
        <div className="pr-repo">
          <strong>{pr.base.repo.full_name}</strong>
          <span className="pr-branch">
            {pr.base.ref} ← {pr.head.ref}
          </span>
        </div>

        <div className="pr-stats">
          <span className="stat">
            <span className="stat-label">コメント:</span>
            <span className="stat-value">{pr.comments}</span>
          </span>
          <span className="stat">
            <span className="stat-label">変更:</span>
            <span className="stat-value">
              +{pr.additions} -{pr.deletions}
            </span>
          </span>
          <span className="stat">
            <span className="stat-label">ファイル:</span>
            <span className="stat-value">{pr.changed_files}</span>
          </span>
        </div>

        <div className="pr-labels">
          {pr.labels.map((label) => (
            <span
              key={label.id}
              className="label"
              style={{
                backgroundColor: `#${label.color}`,
                color: isLight(`#${label.color}`) ? '#000' : '#fff'
              }}
            >
              {label.name}
            </span>
          ))}
        </div>

        <div className="pr-footer">
          <div className="pr-author">
            <img src={pr.user.avatar_url} alt={pr.user.login} className="avatar" />
            <span>{pr.user.login}</span>
          </div>
          <span className="pr-time">{formatDate(pr.updated_at)}</span>
        </div>
      </div>
    </div>
  );
};

// Helper function to determine if a color is light
const isLight = (color: string): boolean => {
  const hex = color.replace('#', '');
  const r = parseInt(hex.substring(0, 2), 16);
  const g = parseInt(hex.substring(2, 4), 16);
  const b = parseInt(hex.substring(4, 6), 16);
  const brightness = (r * 299 + g * 587 + b * 114) / 1000;
  return brightness > 128;
};
