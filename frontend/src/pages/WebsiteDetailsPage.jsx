import { useCallback, useEffect, useState } from 'react';
import MonitoringCharts from '../components/MonitoringCharts';
import StatusBadge from '../components/StatusBadge';
import { fetchWebsiteResults, fetchWebsiteStats } from '../services/api';
import { formatResponseTime, formatTimestamp } from '../utils/format';

const TIME_RANGES = [
  { label: 'All time', hours: 0 },
  { label: 'Last 24h', hours: 24 },
  { label: 'Last 7d', hours: 168 },
];

export default function WebsiteDetailsPage({
  website,
  pollTick,
  onBack,
  onRequestDelete,
}) {
  const [hours, setHours] = useState(0);
  const [results, setResults] = useState([]);
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadDetails = useCallback(async (showLoader = false) => {
    if (showLoader) setLoading(true);
    setError('');

    try {
      const [resultsData, statsData] = await Promise.all([
        fetchWebsiteResults(website.id, hours),
        fetchWebsiteStats(website.id, hours),
      ]);
      setResults(resultsData?.results || []);
      setStats(statsData || null);
    } catch (err) {
      setError(err.message || 'Failed to load monitoring history.');
    } finally {
      setLoading(false);
    }
  }, [website.id, hours]);

  useEffect(() => {
    loadDetails(true);
  }, [loadDetails]);

  useEffect(() => {
    if (pollTick > 0) {
      loadDetails(false);
    }
  }, [pollTick, loadDetails]);

  const latestResult = results[0];
  const currentStatus = latestResult?.status ?? website.latest_status;
  const currentResponseMs =
    latestResult?.response_time_ms ?? website.latest_response_time_ms;

  const uptimeDisplay =
    stats && stats.total_checks > 0 ? `${stats.uptime_percentage.toFixed(2)}%` : '—';

  return (
    <div className="page-stack">
      <div className="breadcrumb-row">
        <button type="button" className="btn btn-ghost btn-sm" onClick={onBack}>
          ← Back to Overview
        </button>
      </div>

      <header className="page-header details-header">
        <div>
          <div className="details-title-row">
            <h1>{website.name}</h1>
            <StatusBadge status={currentStatus} />
          </div>
          <a href={website.url} target="_blank" rel="noreferrer" className="details-url">
            {website.url}
          </a>
        </div>

        <div className="header-actions">
          <div className="range-tabs" role="group" aria-label="Time range">
            {TIME_RANGES.map((range) => (
              <button
                key={range.hours}
                type="button"
                className={`range-tab ${hours === range.hours ? 'range-tab-active' : ''}`}
                onClick={() => setHours(range.hours)}
              >
                {range.label}
              </button>
            ))}
          </div>

          <button
            type="button"
            className="btn btn-danger-ghost"
            onClick={() => onRequestDelete(website)}
          >
            Delete Website
          </button>
        </div>
      </header>

      {error && (
        <div className="alert alert-error alert-with-action" role="alert">
          <span>{error}</span>
          <button type="button" className="btn btn-sm btn-secondary" onClick={() => loadDetails(true)}>
            Retry
          </button>
        </div>
      )}

      <section className="summary-grid stats-grid-5" aria-label="Website reliability statistics">
        <div className="stat-card">
          <span className="stat-label">Uptime ({stats?.time_range || 'All time'})</span>
          <strong className="stat-value">{loading && !stats ? '...' : uptimeDisplay}</strong>
          <span className="stat-hint">
            {stats && stats.total_checks > 0
              ? `${stats.successful_checks} / ${stats.total_checks} successful`
              : 'No checks recorded'}
          </span>
        </div>

        <div className="stat-card">
          <span className="stat-label">Total Checks</span>
          <strong className="stat-value">{loading && !stats ? '...' : stats?.total_checks ?? 0}</strong>
          <span className="stat-hint">{stats?.time_range || 'All time'}</span>
        </div>

        <div className="stat-card stat-card-up">
          <span className="stat-label">Successful Checks</span>
          <strong className="stat-value">{loading && !stats ? '...' : stats?.successful_checks ?? 0}</strong>
          <span className="stat-hint">HTTP 200–499</span>
        </div>

        <div className={`stat-card ${stats?.failed_checks > 0 ? 'stat-card-down' : ''}`}>
          <span className="stat-label">Failed Checks</span>
          <strong className="stat-value">{loading && !stats ? '...' : stats?.failed_checks ?? 0}</strong>
          <span className="stat-hint">5xx, timeout, or network error</span>
        </div>

        <div className="stat-card">
          <span className="stat-label">Avg Response Time</span>
          <strong className="stat-value">
            {loading && !stats
              ? '...'
              : stats && stats.total_checks > 0
              ? formatResponseTime(stats.avg_response_time_ms)
              : formatResponseTime(currentResponseMs)}
          </strong>
          <span className="stat-hint">
            Latest: {formatResponseTime(currentResponseMs)}
          </span>
        </div>
      </section>

      {loading && results.length === 0 ? (
        <div className="card">
          <div className="table-skeleton">
            {[1, 2, 3].map((row) => (
              <div key={row} className="skeleton-row" />
            ))}
          </div>
        </div>
      ) : results.length === 0 ? (
        <div className="card empty-state">
          <h3>No monitoring history for this range</h3>
          <p>
            Wait for the Go background scheduler cycle or click &ldquo;Check Now&rdquo; on the overview page.
          </p>
        </div>
      ) : (
        <>
          <MonitoringCharts results={results} />

          <section className="section-block">
            <div className="section-header">
              <h2>Check History</h2>
              <span className="section-count">{results.length} records</span>
            </div>
            <div className="card table-card">
              <div className="table-responsive">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Checked At</th>
                      <th>Status</th>
                      <th>HTTP Code</th>
                      <th>Response Time</th>
                      <th>Error Details</th>
                    </tr>
                  </thead>
                  <tbody>
                    {results.map((item) => (
                      <tr key={item.id}>
                        <td>{formatTimestamp(item.checked_at)}</td>
                        <td>
                          <StatusBadge status={item.status} />
                        </td>
                        <td>
                          <span className="mono-pill">
                            {item.status_code ? item.status_code : '—'}
                          </span>
                        </td>
                        <td>
                          <span className="mono-text">{formatResponseTime(item.response_time_ms)}</span>
                        </td>
                        <td className="error-cell">
                          {item.error_message ? (
                            <span className="site-error-note">{item.error_message}</span>
                          ) : (
                            <span className="muted-dash">—</span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </section>
        </>
      )}
    </div>
  );
}
