import React, { useEffect, useState } from 'react';
import { useAppStore } from '../store/appStore';
import { PRCard } from '../components/PRCard';
import './Pages.css';

export const PullRequestsPage: React.FC = () => {
  const { pullRequests, isLoadingPRs, prError, fetchPullRequests, settings } = useAppStore();
  const [filterState, setFilterState] = useState<'all' | 'open' | 'draft'>('all');

  useEffect(() => {
    if (settings?.githubToken && pullRequests.length === 0) {
      fetchPullRequests();
    }
  }, [settings?.githubToken, fetchPullRequests, pullRequests.length]);

  const filteredPRs = pullRequests.filter((pr) => {
    if (filterState === 'all') return true;
    if (filterState === 'open') return pr.state === 'open';
    if (filterState === 'draft') return pr.draft;
    return true;
  });

  return (
    <div className="page-container">
      <div className="page-header">
        <h1>プルリクエスト</h1>
        <div className="page-controls">
          <div className="filter-buttons">
            <button
              className={`filter-btn ${filterState === 'all' ? 'active' : ''}`}
              onClick={() => setFilterState('all')}
            >
              すべて ({pullRequests.length})
            </button>
            <button
              className={`filter-btn ${filterState === 'open' ? 'active' : ''}`}
              onClick={() => setFilterState('open')}
            >
              オープン ({pullRequests.filter((p) => p.state === 'open').length})
            </button>
            <button
              className={`filter-btn ${filterState === 'draft' ? 'active' : ''}`}
              onClick={() => setFilterState('draft')}
            >
              ドラフト ({pullRequests.filter((p) => p.draft).length})
            </button>
          </div>
          <button
            className="btn-refresh"
            onClick={() => fetchPullRequests()}
            disabled={isLoadingPRs}
          >
            {isLoadingPRs ? '更新中...' : '更新'}
          </button>
        </div>
      </div>

      {prError && <div className="error-message">{prError}</div>}

      <div className="pr-list">
        {isLoadingPRs && pullRequests.length === 0 ? (
          <div className="loading">読み込み中...</div>
        ) : filteredPRs.length === 0 ? (
          <div className="empty-state">
            <p>プルリクエストがありません</p>
          </div>
        ) : (
          filteredPRs.map((pr) => <PRCard key={pr.id} pr={pr} />)
        )}
      </div>
    </div>
  );
};
