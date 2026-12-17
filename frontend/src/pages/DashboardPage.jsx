import SummaryCards from '../components/SummaryCards';
import WebsiteTable from '../components/WebsiteTable';
import { formatShortTime } from '../utils/format';

export default function DashboardPage({
  websites,
  loading,
  error,
  notice,
  lastUpdatedAt,
  runningCheck,
  onRefresh,
  onRunChecks,
  onOpenAdd,
  onSelectWebsite,
  onRequestDelete,
}) {
  return (
    <div className="page-stack">
      <header className="page-header">
        <div>
          <h1>Monitoring Overview</h1>
          <p className="page-subtitle">
            Real-time status and response times 
            {lastUpdatedAt ? ` · Updated ${formatShortTime(lastUpdatedAt)}` : ''}.
          </p>
        </div>

        <div className="header-actions">
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onRefresh}
            disabled={loading}
          >
            {loading ? 'Refreshing...' : 'Refresh'}
          </button>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onRunChecks}
            disabled={runningCheck || websites.length === 0}
          >
            {runningCheck ? 'Checking...' : 'Check Now'}
          </button>
          <button type="button" className="btn btn-primary" onClick={onOpenAdd}>
            + Add Website
          </button>
        </div>
      </header>

      {error && (
        <div className="alert alert-error alert-with-action" role="alert">
          <span>{error}</span>
          <button type="button" className="btn btn-sm btn-secondary" onClick={onRefresh}>
            Retry
          </button>
        </div>
      )}

      {notice && (
        <div className="alert alert-success" role="status">
          {notice}
        </div>
      )}

      <SummaryCards websites={websites} />

      <section className="section-block">
        <div className="section-header">
          <h2>Registered Websites</h2>
          <span className="section-count">{websites.length} total</span>
        </div>
        <WebsiteTable
          websites={websites}
          loading={loading}
          onSelectWebsite={onSelectWebsite}
          onRequestDelete={onRequestDelete}
          onOpenAdd={onOpenAdd}
        />
      </section>
    </div>
  );
}
