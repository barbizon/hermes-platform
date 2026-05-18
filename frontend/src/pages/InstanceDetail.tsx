import { useEffect, useState, useCallback } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { api } from '../api';
import type { InstanceDetail as InstanceDetailT } from '../types';
import { InstanceForm } from '../components/InstanceForm';
import { LogStream } from '../components/LogStream';

export function InstanceDetail() {
  const { id = '' } = useParams();
  const nav = useNavigate();
  const [data, setData] = useState<InstanceDetailT | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);

  const reload = useCallback(async () => {
    try {
      setData(await api.get(id));
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  }, [id]);

  useEffect(() => {
    reload();
  }, [reload]);

  useEffect(() => {
    const t = setInterval(reload, 3000);
    return () => clearInterval(t);
  }, [reload]);

  const wrap = async (label: string, fn: () => Promise<void>) => {
    setBusy(label);
    setErr(null);
    setInfo(null);
    try {
      await fn();
      setInfo(`${label} ok`);
      reload();
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      if (msg === 'cancelled') {
        // User dismissed a confirm dialog; not an error.
      } else {
        setErr(msg);
      }
    } finally {
      setBusy(null);
    }
  };

  const onDelete = async () => {
    const ok = window.confirm(
      `Delete this instance?\n\n` +
      `The container will be removed AND the volume directory will be permanently deleted.\n` +
      `This means the bot's MEMORY.md and any learned skills under skills/learned/ will be lost.\n\n` +
      `If you want to keep them, BACK UP FIRST:\n\n` +
      `  tar czf ~/Documents/hermes-platform-${id}-$(date +%F).tar.gz \\\n` +
      `      -C ~/Documents/hermes-platform/instances ${id}\n\n` +
      `Proceed with deletion?`,
    );
    if (!ok) return;
    await wrap('delete', async () => {
      await api.delete(id);
      nav('/');
    });
  };

  const onSave = async (v: { name: string; env: any; config: any }) => {
    await wrap('save', async () => {
      await api.update(id, { name: v.name, env: v.env, config: v.config });
    });
  };

  if (err && !data) return (
    <div>
      <div className="topbar"><h1>Instance</h1><Link to="/" className="btn">← Back</Link></div>
      <div className="banner banner-bad">Error: {err}</div>
    </div>
  );
  if (!data) return <div className="muted">Loading…</div>;

  const statusClass = data.status ? `status-${data.status}` : '';
  return (
    <div>
      <div className="topbar">
        <div>
          <h1 style={{ marginBottom: 4 }}>{data.name}</h1>
          <div className="muted mono" style={{ fontSize: 12 }}>{data.id}</div>
        </div>
        <Link to="/" className="btn">← Back</Link>
      </div>

      {info && <div className="banner banner-info">{info}</div>}
      {err && <div className="banner banner-bad">Error: {err}</div>}

      <div className="card">
        <div className="card-row">
          <div>
            <span className={`status ${statusClass}`}>{data.status || 'no container'}</span>
            <span className="muted" style={{ marginLeft: 12, fontSize: 12 }}>
              container: <span className="mono">{data.containerId ? data.containerId.slice(0, 12) : '—'}</span>
            </span>
            {data.chatPort > 0 && (
              <span className="muted" style={{ marginLeft: 12, fontSize: 12 }}>
                chat: <span className="mono">:{data.chatPort}</span>
              </span>
            )}
          </div>
          <div className="btn-row">
            {data.chatPort > 0 ? (
              <a
                href={`http://127.0.0.1:${data.chatPort}/`}
                target="_blank"
                rel="noreferrer"
                className="btn btn-primary"
                aria-disabled={data.status !== 'running'}
                onClick={(e) => {
                  if (data.status !== 'running') e.preventDefault();
                }}
                style={data.status !== 'running' ? { pointerEvents: 'none', opacity: 0.5 } : undefined}
                title={
                  data.status !== 'running'
                    ? 'Start the container first'
                    : `Open Hermes dashboard chat on :${data.chatPort}`
                }
              >
                Open chat ↗
              </a>
            ) : (
              <button
                className="btn btn-primary"
                disabled={!!busy}
                title="This container predates the chat-dashboard feature. Click Recreate to enable chat."
                onClick={() =>
                  wrap('recreate', async () => {
                    if (
                      !window.confirm(
                        'Recreate container?\n\nThis removes the current container and starts a new one with chat enabled.\nYour memories, learned skills, .env, and config.yaml stay intact (they live in the bind-mounted volume).',
                      )
                    ) throw new Error('cancelled');
                    await api.recreate(id);
                  })
                }
              >
                Recreate (enable chat)
              </button>
            )}
            <button className="btn" disabled={!!busy} onClick={() => wrap('start', () => api.start(id))}>Start</button>
            <button className="btn" disabled={!!busy} onClick={() => wrap('stop', () => api.stop(id))}>Stop</button>
            <button className="btn" disabled={!!busy} onClick={() => wrap('restart', () => api.restart(id))}>Restart</button>
            <button className="btn btn-danger" disabled={!!busy} onClick={onDelete}>Delete</button>
          </div>
        </div>
      </div>

      {data.chatPort === 0 && data.containerId !== '' && (
        <div className="banner banner-warn">
          This container was created before the chat dashboard was wired in. Click
          <strong> Recreate (enable chat) </strong> above to rebuild it. Your volume
          (memories, learned skills, config) is preserved.
        </div>
      )}

      <h2>Logs</h2>
      {data.containerId
        ? <LogStream instanceId={id} />
        : <div className="muted">No container yet. Start the instance to see logs.</div>}

      <h2 style={{ marginTop: 24 }}>Configuration</h2>
      <div className="banner banner-warn">
        After saving, click <strong>Restart</strong> to apply changes — Hermes only reads <code>.env</code> and <code>config.yaml</code> at startup.
      </div>
      <InstanceForm
        initialName={data.name}
        initialEnv={data.env}
        initialConfig={data.config}
        nameLocked
        submitLabel="Save"
        onSubmit={onSave}
      />
    </div>
  );
}
