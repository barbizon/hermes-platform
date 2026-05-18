import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api';
import type { Instance } from '../types';

export function InstanceList() {
  const [items, setItems] = useState<Instance[] | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    api.list()
      .then(setItems)
      .catch((e) => setErr(e instanceof Error ? e.message : String(e)));
  }, []);

  return (
    <div>
      <div className="topbar">
        <h1>Hermes Platform</h1>
        <Link to="/new" className="btn btn-primary">+ New instance</Link>
      </div>

      {err && <div className="banner banner-bad">Error: {err}</div>}

      {!items && !err && <div className="muted">Loading…</div>}
      {items && items.length === 0 && (
        <div className="card muted">
          No instances yet. Click "+ New instance" to create your first Hermes bot.
        </div>
      )}

      {items?.map((it) => (
        <Link key={it.id} to={`/instances/${it.id}`} style={{ color: 'inherit' }}>
          <div className="card">
            <div className="card-row">
              <div>
                <div style={{ fontWeight: 600 }}>{it.name}</div>
                <div className="muted mono" style={{ fontSize: 12, marginTop: 2 }}>
                  {it.id}
                  {it.chatPort > 0 && <> · chat :{it.chatPort}</>}
                </div>
              </div>
              <div className="muted" style={{ fontSize: 12 }}>
                {new Date(it.createdAt).toLocaleString()}
              </div>
            </div>
          </div>
        </Link>
      ))}
    </div>
  );
}
