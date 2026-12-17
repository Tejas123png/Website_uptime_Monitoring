export default function StatusBadge({ status }) {
  if (status === 'UP') {
    return (
      <span className="status-badge status-up">
        <span className="status-dot" aria-hidden="true" />
        UP
      </span>
    );
  }

  if (status === 'DOWN') {
    return (
      <span className="status-badge status-down">
        <span className="status-dot" aria-hidden="true" />
        DOWN
      </span>
    );
  }

  return (
    <span className="status-badge status-unknown">
      <span className="status-dot" aria-hidden="true" />
      Pending
    </span>
  );
}
