import { useEffect, useRef, useState } from 'react';
import { logsWS } from '../api';

/**
 * Streams container stdout/stderr as it's written. Auto-reconnects on
 * disconnect (e.g., when the user clicks Stop then Start, or when the
 * gateway crashes and Docker restarts the container).
 */
export function LogStream({ instanceId }: { instanceId: string }) {
  const [lines, setLines] = useState<string[]>([]);
  const [connected, setConnected] = useState(false);
  const boxRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let ws: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let cancelled = false;

    const connect = () => {
      if (cancelled) return;
      ws = logsWS(instanceId);
      ws.onopen = () => {
        setConnected(true);
      };
      ws.onclose = () => {
        setConnected(false);
        if (!cancelled) {
          // Container may have been stopped or restarted. Try again soon.
          retryTimer = setTimeout(connect, 1500);
        }
      };
      ws.onerror = () => {
        // onclose will fire too and handle the reconnect.
      };
      ws.onmessage = (ev) => {
        const text = typeof ev.data === 'string' ? ev.data : '';
        setLines((prev) => {
          const next = [...prev, ...text.split('\n').filter(Boolean)];
          // Cap to keep memory bounded.
          return next.length > 2000 ? next.slice(-2000) : next;
        });
      };
    };

    connect();

    return () => {
      cancelled = true;
      if (retryTimer) clearTimeout(retryTimer);
      if (ws) ws.close();
    };
  }, [instanceId]);

  useEffect(() => {
    if (boxRef.current) boxRef.current.scrollTop = boxRef.current.scrollHeight;
  }, [lines]);

  return (
    <>
      <div className="muted" style={{ marginBottom: 6, fontSize: 12 }}>
        {connected ? 'streaming' : 'connecting…'}
      </div>
      <div className="logs" ref={boxRef}>
        {lines.length === 0
          ? <span className="muted">waiting for log output…</span>
          : lines.join('\n')}
      </div>
    </>
  );
}
