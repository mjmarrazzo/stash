import { streamAction } from './live';

export function watchEntries(refresh: () => void, setLive: (live: boolean) => void) {
  if (typeof EventSource === 'undefined') return;

  let source: EventSource | undefined;
  let timer: ReturnType<typeof setTimeout>;

  // A proxy can leave a connection open while buffering every heartbeat.
  function restartAfter(ms: number) {
    clearTimeout(timer);
    timer = setTimeout(connect, ms);
  }

  function connect() {
    source?.close();
    setLive(false);
    try {
      source = new EventSource('/api/events');
    } catch {
      restartAfter(30_000);
      return;
    }
    restartAfter(45_000);
    source.onmessage = ({ data }) => {
      const action = streamAction(data);
      if (action === 'ignore') return;
      restartAfter(45_000);
      setLive(true);
      if (action === 'refresh') refresh();
    };
    source.onerror = () => {
      setLive(false);
      // EventSource retries transient errors itself. An HTTP rejection can close it permanently.
      if (source?.readyState === EventSource.CLOSED) restartAfter(30_000);
    };
  }

  connect();
  return () => {
    clearTimeout(timer);
    source?.close();
    setLive(false);
  };
}
