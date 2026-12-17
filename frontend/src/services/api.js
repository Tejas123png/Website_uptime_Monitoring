const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080').replace(/\/+$/, '');

async function request(path, options = {}) {
  const url = `${API_BASE_URL}${path}`;

  let response;
  try {
    response = await fetch(url, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
    });
  } catch {
    throw new Error(`Unable to reach backend at ${API_BASE_URL}. Please check if the Go server is running.`);
  }

  let data = null;
  const contentType = response.headers.get('content-type') || '';
  if (contentType.includes('application/json')) {
    try {
      data = await response.json();
    } catch {
      data = null;
    }
  }

  if (!response.ok) {
    const message = data?.error || `Request failed with status ${response.status}`;
    const err = new Error(message);
    err.status = response.status;
    throw err;
  }

  return data;
}

export function fetchWebsites() {
  return request('/api/websites');
}

export function createWebsite(payload) {
  return request('/api/websites', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function deleteWebsite(id) {
  return request(`/api/websites/${id}`, {
    method: 'DELETE',
  });
}

export function fetchWebsiteResults(id, hours = 0) {
  const query = hours > 0 ? `?hours=${hours}` : '';
  return request(`/api/websites/${id}/results${query}`);
}

export function fetchWebsiteStats(id, hours = 0) {
  const query = hours > 0 ? `?hours=${hours}` : '';
  return request(`/api/websites/${id}/stats${query}`);
}

export function triggerMonitorRun() {
  return request('/api/monitor/run', {
    method: 'POST',
  });
}

export { API_BASE_URL };
