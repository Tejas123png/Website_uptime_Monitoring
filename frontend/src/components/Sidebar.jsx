export default function Sidebar({
  activeView,
  websitesCount,
  downCount,
  pollIntervalSec,
  theme,
  onToggleTheme,
  onNavigateDashboard,
  onOpenAdd,
  mobileOpen,
  onCloseMobile,
}) {
  const isDark = theme === 'dark';

  return (
    <>
      {mobileOpen && (
        <div className="sidebar-overlay" onClick={onCloseMobile} aria-hidden="true" />
      )}
      <aside className={`sidebar ${mobileOpen ? 'sidebar-open' : ''}`}>
        <div className="sidebar-brand">
          <div className="brand-mark" aria-hidden="true">
            ●
          </div>
          <div>
            <div className="brand-title">PulseWatch</div>
            <div className="brand-subtitle">Uptime Monitor</div>
          </div>
        </div>

        <nav className="sidebar-nav" aria-label="Primary navigation">
          <button
            type="button"
            className={`nav-item ${activeView === 'dashboard' ? 'nav-item-active' : ''}`}
            onClick={() => {
              onNavigateDashboard();
              onCloseMobile();
            }}
          >
            <span>Overview</span>
            <span className="nav-badge">{websitesCount}</span>
          </button>

          <button
            type="button"
            className="nav-item"
            onClick={() => {
              onOpenAdd();
              onCloseMobile();
            }}
          >
            <span>+ Add Website</span>
          </button>
        </nav>

        <div className="sidebar-footer">
          <button
            type="button"
            role="switch"
            aria-checked={isDark}
            className="theme-toggle-row"
            onClick={onToggleTheme}
          >
            <span className="theme-toggle-label">
              {isDark ? 'Dark Mode' : 'Light Mode'}
            </span>
            <span className={`theme-switch ${isDark ? 'theme-switch-on' : ''}`} aria-hidden="true">
              <span className="theme-switch-thumb" />
            </span>
          </button>

          <div className="sidebar-status-row">
            <span className={`live-dot ${downCount > 0 ? 'live-dot-warn' : 'live-dot-ok'}`} />
            <span>
              {downCount > 0 ? `${downCount} endpoint${downCount === 1 ? '' : 's'} down` : 'All systems operational'}
            </span>
          </div>
          <div className="sidebar-meta">Auto-refresh: every {pollIntervalSec}s</div>
        </div>
      </aside>
    </>
  );
}
