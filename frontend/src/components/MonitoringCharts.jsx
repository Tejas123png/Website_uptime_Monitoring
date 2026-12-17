import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { formatShortTime, formatTimestamp } from '../utils/format';

export default function MonitoringCharts({ results }) {
  if (!results || results.length === 0) {
    return null;
  }

  // Backend returns newest first; charts read chronologically left-to-right.
  const chronological = [...results].reverse().map((item) => ({
    id: item.id,
    time: formatShortTime(item.checked_at),
    fullTime: formatTimestamp(item.checked_at),
    responseTimeMs: item.response_time_ms,
    status: item.status,
    statusCode: item.status_code,
  }));

  return (
    <div className="charts-stack">
      <section className="card chart-card">
        <div className="card-header-row">
          <div>
            <h3>Response Time (ms)</h3>
            <p className="card-subtitle">Chronological latency across recorded checks</p>
          </div>
        </div>

        <div className="chart-container">
          <ResponsiveContainer width="100%" height={260}>
            <AreaChart data={chronological} margin={{ top: 10, right: 16, left: 0, bottom: 0 }}>
              <defs>
                <linearGradient id="rtFill" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="#2563eb" stopOpacity={0.22} />
                  <stop offset="95%" stopColor="#2563eb" stopOpacity={0.01} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="rgba(148, 163, 184, 0.25)" vertical={false} />
              <XAxis
                dataKey="time"
                tick={{ fontSize: 12, fill: '#94a3b8' }}
                tickLine={false}
                axisLine={{ stroke: 'rgba(148, 163, 184, 0.25)' }}
                minTickGap={24}
              />
              <YAxis
                tick={{ fontSize: 12, fill: '#94a3b8' }}
                tickLine={false}
                axisLine={false}
                unit=" ms"
                width={65}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: '#0f172a',
                  border: 'none',
                  borderRadius: '8px',
                  color: '#f8fafc',
                  fontSize: '12px',
                }}
                labelFormatter={(_, payload) => payload?.[0]?.payload?.fullTime || ''}
                formatter={(value) => [`${value} ms`, 'Response Time']}
              />
              <Area
                type="monotone"
                dataKey="responseTimeMs"
                stroke="#2563eb"
                strokeWidth={2}
                fill="url(#rtFill)"
                activeDot={{ r: 4 }}
              />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </section>

      <section className="card chart-card">
        <div className="card-header-row">
          <div>
            <h3>Availability Timeline</h3>
            <p className="card-subtitle">
              Recent {chronological.length} check{chronological.length === 1 ? '' : 's'} (oldest → newest)
            </p>
          </div>
          <div className="legend-row">
            <span className="legend-item">
              <span className="legend-swatch swatch-up" /> UP
            </span>
            <span className="legend-item">
              <span className="legend-swatch swatch-down" /> DOWN
            </span>
          </div>
        </div>

        <div className="availability-strip" role="list" aria-label="Availability check history">
          {chronological.map((item) => (
            <div
              key={item.id}
              role="listitem"
              className={`availability-bar ${item.status === 'UP' ? 'bar-up' : 'bar-down'}`}
              title={`${item.fullTime} — ${item.status}${item.statusCode ? ` (${item.statusCode})` : ''} — ${item.responseTimeMs} ms`}
            />
          ))}
        </div>
      </section>
    </div>
  );
}
