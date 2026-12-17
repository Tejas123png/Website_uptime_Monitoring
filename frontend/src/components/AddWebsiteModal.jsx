import { useState } from 'react';
import { validateWebsiteForm } from '../utils/format';

export default function AddWebsiteModal({ isOpen, onClose, onAdd }) {
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  if (!isOpen) return null;

  function handleClose() {
    if (submitting) return;
    setError('');
    onClose();
  }

  async function handleSubmit(e) {
    e.preventDefault();
    const validationError = validateWebsiteForm(name, url);
    if (validationError) {
      setError(validationError);
      return;
    }

    setError('');
    setSubmitting(true);
    try {
      await onAdd({ name: name.trim(), url: url.trim() });
      setName('');
      setUrl('');
      onClose();
    } catch (err) {
      setError(err.message || 'Failed to add website.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="add-website-title">
      <div className="modal-card">
        <div className="modal-header">
          <div>
            <h2 id="add-website-title">Add Website</h2>
            <p className="modal-subtitle">Register a public HTTP or HTTPS endpoint to monitor.</p>
          </div>
          <button type="button" className="icon-btn" onClick={handleClose} aria-label="Close modal">
            ✕
          </button>
        </div>

        <form onSubmit={handleSubmit} noValidate>
          {error && (
            <div className="alert alert-error" role="alert">
              {error}
            </div>
          )}

          <div className="form-group">
            <label htmlFor="website-name">Website Name</label>
            <input
              id="website-name"
              type="text"
              placeholder="e.g. Marketing Site"
              value={name}
              onChange={(e) => setName(e.target.value)}
              maxLength={100}
              disabled={submitting}
              autoFocus
            />
          </div>

          <div className="form-group">
            <label htmlFor="website-url">Website URL</label>
            <input
              id="website-url"
              type="url"
              placeholder="https://example.com"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              disabled={submitting}
            />
          </div>

          <div className="modal-actions">
            <button type="button" className="btn btn-secondary" onClick={handleClose} disabled={submitting}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Adding...' : 'Add Website'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
