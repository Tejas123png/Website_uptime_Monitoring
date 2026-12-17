import { formatResponseTime } from '../utils/format';

export default function SummaryCards({ websites }) {
  const total = websites.length;
  const upCount = websites.filter((w) => w.latest_status === 'UP').length;
  const downCount = websites.filter((w) => w.latest_status === 'DOWN').length;

  const checkedWithLatency = websites.filter(
    (w) => w.latest_response_time_ms !== null && w.latest_response_time_ms !== undefined
  );

  const avgResponseMs =
    checkedWithLatency.length > 0
      ? checkedWithLatency.reduce((sum, w) => sum + w.latest_response_time_ms, 0) /
        checkedWithLatency.length
      : null;

  const cards = [
    {
      label: 'Total Websites',
      value: total,
      hint: total === 1 ? '1 monitored endpoint' : `${total} monitored endpoints`,
      tone: 'neutral',
    },
    {
      label: 'Websites UP',
      value: upCount,
      hint: total > 0 ? `${Math.round((upCount / total) * 100)}% of registered` : 'No endpoints yet',
      tone: 'up',
    },
    {
      label: 'Websites DOWN',
      value: downCount,
      hint: downCount > 0 ? 'Requires attention' : 'No active outages',
      tone: downCount > 0 ? 'down' : 'neutral',
    },
    {
      label: 'Avg Response Time',
      value: formatResponseTime(avgResponseMs),
      hint:
        checkedWithLatency.length > 0
          ? `Across ${checkedWithLatency.length} checked site${checkedWithLatency.length === 1 ? '' : 's'}`
          : 'Waiting for first check',
      tone: 'neutral',
    },
  ];

  return (
    <section className="summary-grid" aria-label="Monitoring summary">
      {cards.map((card) => (
        <div key={card.label} className={`stat-card stat-card-${card.tone}`}>
          <span className="stat-label">{card.label}</span>
          <strong className="stat-value">{card.value}</strong>
          <span className="stat-hint">{card.hint}</span>
        </div>
      ))}
    </section>
  );
}
