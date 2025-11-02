import React from 'react';
import { useAppStore } from '../store/appStore';
import './Sidebar.css';

interface SidebarProps {
  currentPage: 'pullRequests' | 'notifications' | 'settings';
  onPageChange: (page: 'pullRequests' | 'notifications' | 'settings') => void;
}

export const Sidebar: React.FC<SidebarProps> = ({ currentPage, onPageChange }) => {
  const { notifications } = useAppStore();
  const unreadCount = notifications.filter((n) => n.unread).length;

  const menuItems = [
    {
      id: 'pullRequests',
      label: 'プルリクエスト',
      icon: '📋',
      badge: null
    },
    {
      id: 'notifications',
      label: '通知',
      icon: '🔔',
      badge: unreadCount > 0 ? unreadCount : null
    },
    {
      id: 'settings',
      label: '設定',
      icon: '⚙️',
      badge: null
    }
  ];

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <h1 className="app-title">Ayase</h1>
      </div>

      <nav className="sidebar-nav">
        {menuItems.map((item) => (
          <button
            key={item.id}
            className={`nav-item ${currentPage === item.id ? 'active' : ''}`}
            onClick={() => onPageChange(item.id as 'pullRequests' | 'notifications' | 'settings')}
          >
            <span className="nav-icon">{item.icon}</span>
            <span className="nav-label">{item.label}</span>
            {item.badge && <span className="nav-badge">{item.badge}</span>}
          </button>
        ))}
      </nav>

      <div className="sidebar-footer">
        <p className="version">v0.1.0</p>
      </div>
    </aside>
  );
};
