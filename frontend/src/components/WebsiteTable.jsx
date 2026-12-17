import StatusBadge from './StatusBadge';
import { formatRelativeTime, formatResponseTime, formatTimestamp } from '../utils/format';

export default function WebsiteTable({ websites, loading, onSelectWebsite, onRequestDelete, onOpenAdd }) {
  if (loading && websites.length === 0) {
    return (
      <div className="card">
        <div className="table-skeleton">
          {[1, 2, 3].map((row) => (
            <div key={row} className="skeleton-row" />
          ))}
        </div>
      </div>
    );
  }

  if (websites.length === 0) {
    return (
      <div className="card empty-state">
        <h3>No websites registered yet</h3>
        <p>Add your first HTTP or HTTPS endpoint to start tracking uptime and response times.</p>
        <button type="button" className="btn btn-primary" onClick={onOpenAdd}>
          + Add Website
        </button>
      </div>
    );
  }

  return (
    <div className="card table-card">
      <div className="table-responsive">
        <table className="data-table">
          <thead>
            <tr>
              <th>Website</th>
              <th>Status</th>
              <th>HTTP Code</th>
              <th>Response Time</th>
              <th>Last Checked</th>
              <th className="text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {websites.map((site) => (
              <tr key={site.id}>
                <td>
                  <div className="site-cell">
                    <button
                      type="button"
                      className="site-name-link"
                      onClick={() => onSelectWebsite(site)}
                    >
                      {site.name}
                    </button>
                    <a
                      href={site.url}
                      target="_blank"
                      rel="noreferrer"
                      className="site-url-link"
                    >
                      {site.url}
                    </a>
                    {site.latest_status === 'DOWN' && site.latest_error_message && (
                      <span className="site-error-note" title={site.latest_error_message}>
                        {site.latest_error_message}
                      </span>
                    )}
                  </div>
                </td>
                <td>
                  <StatusBadge status={site.latest_status} />
                </td>
                <td>
                  <span className="mono-pill">
                    {site.latest_status_code ? site.latest_status_code : '—'}
                  </span>
                </td>
                <td>
                  <span className="mono-text">{formatResponseTime(site.latest_response_time_ms)}</span>
                </td>
                <td>
                  <div className="time-cell" title={formatTimestamp(site.last_checked_at)}>
                    <span>{site.last_checked_at ? formatRelativeTime(site.last_checked_at) : 'Not checked'}</span>
                    {site.last_checked_at && (
                      <small>{formatTimestamp(site.last_checked_at)}</small>
                    )}
                  </div>
                </td>
                <td className="text-right">
                  <div className="row-actions">
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      onClick={() => onSelectWebsite(site)}
                    >
                      Details
                    </button>
                    <button
                      type="button"
                      className="btn btn-danger-ghost btn-sm"
                      onClick={() => onRequestDelete(site)}
                    >
                      Delete
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
