import { useCallback, useEffect, useState } from 'react';
import AddWebsiteModal from './components/AddWebsiteModal';
import ConfirmDialog from './components/ConfirmDialog';
import Sidebar from './components/Sidebar';
import DashboardPage from './pages/DashboardPage';
import WebsiteDetailsPage from './pages/WebsiteDetailsPage';
import {
  createWebsite,
  deleteWebsite,
  fetchWebsites,
  triggerMonitorRun,
} from './services/api';

const parsedPollMs = Number(import.meta.env.VITE_POLL_INTERVAL_MS);
const POLL_INTERVAL_MS = Number.isFinite(parsedPollMs) && parsedPollMs >= 2000 ? parsedPollMs : 15000;

function getInitialTheme() {
  const saved = window.localStorage.getItem('theme');
  if (saved === 'dark' || saved === 'light') return saved;
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export default function App() {
  const [theme, setTheme] = useState(getInitialTheme);
  const [websites, setWebsites] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [lastUpdatedAt, setLastUpdatedAt] = useState(null);
  const [pollTick, setPollTick] = useState(0);

  const [selectedWebsiteId, setSelectedWebsiteId] = useState(null);
  const [isAddOpen, setIsAddOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState('');
  const [runningCheck, setRunningCheck] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const loadWebsites = useCallback(async (showLoading = false) => {
    if (showLoading) setLoading(true);
    try {
      const data = await fetchWebsites();
      setWebsites(data?.websites || []);
      setError('');
      setLastUpdatedAt(new Date().toISOString());
    } catch (err) {
      setError(err.message || 'Failed to load websites.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    window.localStorage.setItem('theme', theme);
  }, [theme]);

  useEffect(() => {
    loadWebsites(true);
  }, [loadWebsites]);

  // Single polling interval cleaned up automatically on unmount.
  useEffect(() => {
    const timerId = window.setInterval(() => {
      loadWebsites(false);
      setPollTick((prev) => prev + 1);
    }, POLL_INTERVAL_MS);

    return () => {
      window.clearInterval(timerId);
    };
  }, [loadWebsites]);

  async function handleAddWebsite(payload) {
    const created = await createWebsite(payload);
    setNotice(`Added "${created.name}" to monitoring.`);
    await loadWebsites(false);
  }

  async function handleConfirmDelete() {
    if (!deleteTarget) return;
    setDeleting(true);
    setDeleteError('');
    try {
      await deleteWebsite(deleteTarget.id);
      if (selectedWebsiteId === deleteTarget.id) {
        setSelectedWebsiteId(null);
      }
      setNotice(`Deleted "${deleteTarget.name}".`);
      setDeleteTarget(null);
      await loadWebsites(false);
    } catch (err) {
      setDeleteError(err.message || 'Failed to delete website.');
    } finally {
      setDeleting(false);
    }
  }

  async function handleRunChecks() {
    setRunningCheck(true);
    setError('');
    setNotice('');
    try {
      const summary = await triggerMonitorRun();
      setNotice(`Check completed: ${summary.up} UP, ${summary.down} DOWN (${summary.total} total).`);
      await loadWebsites(false);
      setPollTick((prev) => prev + 1);
    } catch (err) {
      setError(err.message || 'Failed to run monitoring checks.');
    } finally {
      setRunningCheck(false);
    }
  }

  const selectedWebsite = websites.find((w) => w.id === selectedWebsiteId) || null;
  const downCount = websites.filter((w) => w.latest_status === 'DOWN').length;

  return (
    <div className="app-shell">
      <Sidebar
        activeView={selectedWebsite ? 'details' : 'dashboard'}
        websitesCount={websites.length}
        downCount={downCount}
        pollIntervalSec={Math.round(POLL_INTERVAL_MS / 1000)}
        theme={theme}
        onToggleTheme={() => setTheme((prev) => (prev === 'dark' ? 'light' : 'dark'))}
        onNavigateDashboard={() => setSelectedWebsiteId(null)}
        onOpenAdd={() => setIsAddOpen(true)}
        mobileOpen={mobileMenuOpen}
        onCloseMobile={() => setMobileMenuOpen(false)}
      />

      <div className="main-area">
        <div className="mobile-topbar">
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => setMobileMenuOpen(true)}
            aria-label="Open menu"
          >
            ☰ Menu
          </button>
          <span className="mobile-brand">PulseWatch</span>
          <div className="mobile-topbar-actions">
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => setTheme((prev) => (prev === 'dark' ? 'light' : 'dark'))}
              aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
              title={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
            >
              {theme === 'dark' ? '☀' : '☾'}
            </button>
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => setIsAddOpen(true)}
            >
              + Add
            </button>
          </div>
        </div>

        <main className="content-container">
          {selectedWebsite ? (
            <WebsiteDetailsPage
              website={selectedWebsite}
              pollTick={pollTick}
              onBack={() => setSelectedWebsiteId(null)}
              onRequestDelete={(site) => {
                setDeleteError('');
                setDeleteTarget(site);
              }}
            />
          ) : (
            <DashboardPage
              websites={websites}
              loading={loading}
              error={error}
              notice={notice}
              lastUpdatedAt={lastUpdatedAt}
              runningCheck={runningCheck}
              onRefresh={() => loadWebsites(true)}
              onRunChecks={handleRunChecks}
              onOpenAdd={() => setIsAddOpen(true)}
              onSelectWebsite={(site) => setSelectedWebsiteId(site.id)}
              onRequestDelete={(site) => {
                setDeleteError('');
                setDeleteTarget(site);
              }}
            />
          )}
        </main>
      </div>

      <AddWebsiteModal
        isOpen={isAddOpen}
        onClose={() => setIsAddOpen(false)}
        onAdd={handleAddWebsite}
      />

      <ConfirmDialog
        isOpen={Boolean(deleteTarget)}
        title="Delete Website"
        message={
          deleteTarget
            ? `Are you sure you want to remove "${deleteTarget.name}" (${deleteTarget.url}) and all its monitoring history?`
            : ''
        }
        confirmLabel="Delete Website"
        loading={deleting}
        error={deleteError}
        onConfirm={handleConfirmDelete}
        onCancel={() => {
          if (!deleting) {
            setDeleteError('');
            setDeleteTarget(null);
          }
        }}
      />
    </div>
  );
}
