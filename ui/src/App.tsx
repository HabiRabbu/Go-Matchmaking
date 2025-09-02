import React, { useEffect, useMemo, useRef, useState } from "react";

type QueueDetailRow = {
  id: string;
  mmr: number;
  ping_ms: number;
  wait_sec: number;
  tol_now: number;
  best_possible_diff: number;
};

type Match = {
  id: string;
  players: string[];
  created_at: string;
};

type EloEntry = {
  player_id: string;
  elo: number;
  wins: number;
  losses: number;
};

type LeaderboardResponse = {
  total: number;
  entries: EloEntry[];
};

function useInterval(fn: () => void, ms: number) {
  const ref = useRef(fn);
  useEffect(() => { ref.current = fn; }, [fn]);
  useEffect(() => {
    const id = setInterval(() => ref.current(), ms);
    return () => clearInterval(id);
  }, [ms]);
}

async function j<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const txt = await res.text().catch(() => "");
    throw new Error(`${res.status} ${res.statusText}${txt ? ` – ${txt}` : ""}`);
  }
  return res.json();
}

export default function App() {
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [action, setAction] = useState<null | "seed" | "start" | "stop" | "refreshMatches" | "refreshBoard">(null);

  const [queueRows, setQueueRows] = useState<QueueDetailRow[]>([]);
  const [queueCount, setQueueCount] = useState<number>(0);
  const [matches, setMatches] = useState<Match[]>([]);
  const [board, setBoard] = useState<LeaderboardResponse | null>(null);
  const [lbFlash, setLbFlash] = useState<Record<string, "up" | "down" | undefined>>({});

  const [seederRunning, setSeederRunning] = useState<boolean>(false);

  const [myPlayerId, setMyPlayerId] = useState<string | null>(null);

  const loadQueue = async () => {
    try {
      const [detail, info] = await Promise.all([
        fetch("/debug/queue/detail").then(j<QueueDetailRow[]>),
        fetch("/debug/queue").then(j<{ ids: string[]; len: number }>)
      ]);
      setQueueRows(detail);
      setQueueCount(info.len);
    } catch (e: any) {
      setError(e.message);
    }
  };

  const loadMatches = async () => {
    try { setMatches(await fetch("/matches").then(j<Match[]>)); }
    catch (e: any) { setError(e.message); }
  };

  const loadBoard = async () => {
    try {
      const next = await fetch("/leaderboard?limit=20").then(j<LeaderboardResponse>);
      if (board) {
        const prevMap = new Map(board.entries.map(e => [e.player_id, e]));
        const flashes: Record<string, "up" | "down"> = {};
        next.entries.forEach(e => {
          const old = prevMap.get(e.player_id);
          if (!old) return;
          if (e.wins > old.wins || e.elo > old.elo) flashes[e.player_id] = "up";
          else if (e.losses > old.losses || e.elo < old.elo) flashes[e.player_id] = "down";
        });
        if (Object.keys(flashes).length) {
          setLbFlash(flashes);
          setTimeout(() => setLbFlash({}), 800);
        }
      }
      setBoard(next);
    } catch (e: any) { setError(e.message); }
  };

  const loadSeederStatus = async () => {
    try {
      const s = await fetch("/debug/seed/status").then(j<{ running: boolean }>)
      setSeederRunning(!!s.running);
    } catch {/* ignore */ }
  }

  useEffect(() => { loadQueue(); loadMatches(); loadBoard(); loadSeederStatus(); }, []);
  useInterval(loadQueue, 2000);
  useInterval(loadMatches, 3000);
  useInterval(loadBoard, 5000);
  useInterval(loadSeederStatus, 2000);

  const seedThousand = async () => {
    setError(null); setBusy(true); setAction("seed");
    try {
      await fetch("/debug/seed", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ count: 1000 })
      }).then(j as any);
      await loadQueue(); await loadBoard();
    } catch (e: any) { setError(e.message); } finally { setBusy(false); setAction(null); }
  };

  const seedStart = async () => {
    setError(null); setBusy(true); setAction("start");
    try {
      await fetch("/debug/seed/start", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          use_existing: true,
          create_new: false,
          interval_ms: 2000,
          batch: 5,
          mmr_min: 500,
          mmr_max: 2400,
          ping_min: 5,
          ping_max: 90,
          platforms: ["pc", "ps", "xb"]
        })
      }).then(j as any);
      await loadSeederStatus();
    } catch (e: any) { setError(e.message); } finally { setBusy(false); }
  };

  const seedStop = async () => {
    setError(null); setBusy(true);
    try {
      await fetch("/debug/seed/stop", { method: "POST" }).then(j as any);
      await loadSeederStatus();
    } catch (e: any) { setError(e.message); } finally { setBusy(false); setAction(null); }
  };

  return (
    <div style={styles.page}>
      {/* Header / Banner */}
      <header style={styles.header}>
        <div>
          <h1 style={styles.title}>Go Matchmaking Dashboard</h1>
          <p style={styles.subtitle}>Frontend (Vite) → Go API via proxy · Queue / Matches / Leaderboard</p>
        </div>
        <div style={styles.actions}>
          <button onClick={seedThousand} disabled={busy} style={{ ...styles.btnPrimary, opacity: action === "seed" ? 0.7 : 1 }}>
            {action === "seed" ? "Seeding…" : "Seed 1000"}
          </button>
          <button onClick={seedStart} disabled={busy || seederRunning} style={{ ...styles.btnDefault, opacity: action === "start" ? 0.7 : 1 }}>
            {action === "start" ? "Starting…" : "Start Seeder"}
          </button>
          <button onClick={seedStop} disabled={busy || !seederRunning} style={{ ...styles.btnDanger, opacity: action === "stop" ? 0.7 : 1 }}>
            {action === "stop" ? "Stopping…" : "Stop Seeder"}
          </button>
        </div>
      </header>

      {error && (
        <div style={styles.error}>
          <strong>Error:</strong> {error}
        </div>
      )}

      {/* 3 Columns */}
      <main style={styles.columns}>
        {/* Left: Queue */}
        <section style={styles.card}>
          <h2 style={styles.h2}>Queued Players <span style={styles.pill}>{queueCount}</span></h2>
          <div style={{ display: "grid", gap: 8 }}>
            {queueRows.map((r) => (
              <div key={r.id} style={{
                ...styles.playerCard,
                ...(r.id === myPlayerId ? styles.playerCardMine : null)
              }}>
                <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
                  <div style={{ fontWeight: 600, overflow: "hidden", textOverflow: "ellipsis" }}>{r.id}</div>
                  <div style={{ opacity: 0.7 }}>{r.ping_ms}ms</div>
                </div>
                <div style={{ display: "flex", gap: 12, fontSize: 12, opacity: 0.9 }}>
                  <span>MMR <b>{r.mmr}</b></span>
                  <span>Wait <b>{r.wait_sec}s</b></span>
                  <span>Tol ±<b>{r.tol_now}</b></span>
                  <span>Best diff <b>{r.best_possible_diff >= 0 ? r.best_possible_diff : "—"}</b></span>
                </div>
              </div>
            ))}
            {queueRows.length === 0 && (
              <div style={styles.empty}>Queue is empty.</div>
            )}
          </div>
        </section>

        {/* Middle: Matches */}
        <section style={styles.card}>
          <h2 style={styles.h2}>
            Active Matches{" "}
            <button
              onClick={async () => { setAction("refreshMatches"); try { await loadMatches(); } finally { setAction(null); } }}
              style={{ ...styles.btnTiny, opacity: action === "refreshMatches" ? 0.7 : 1 }}
            >
              {action === "refreshMatches" ? "Refreshing…" : "Refresh"}
            </button>
          </h2>
          <div style={{ display: "grid", gap: 8 }}>
            {matches.map(m => (
              <div key={m.id} style={styles.matchCard}>
                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                  <div style={{ fontWeight: 600 }}>#{m.id}</div>
                  <div style={{ fontSize: 12, opacity: 0.7 }}>{new Date(m.created_at).toLocaleTimeString()}</div>
                </div>
                <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginTop: 6 }}>
                  {m.players?.map(pid => (
                    <code key={pid} style={styles.tag}>{pid}</code>
                  ))}
                </div>
              </div>
            ))}
            {matches.length === 0 && (
              <div style={styles.empty}>No active matches.</div>
            )}
          </div>
        </section>

        {/* Right: Leaderboard */}
        <section style={styles.card}>
          <h2 style={styles.h2}>
            Leaderboard{" "}
            <button
              onClick={async () => { setAction("refreshBoard"); try { await loadBoard(); } finally { setAction(null); } }}
              style={{ ...styles.btnTiny, opacity: action === "refreshBoard" ? 0.7 : 1 }}
            >
              {action === "refreshBoard" ? "Refreshing…" : "Refresh"}
            </button>
          </h2>
          <ol style={{ listStyle: "none", padding: 0, margin: 0 }}>
            {board?.entries?.map((e, idx) => (
              <li
                key={e.player_id}
                style={{ 
                  ...styles.lbRow,
                  ...(lbFlash[e.player_id]==="up" ? styles.flashUp : lbFlash[e.player_id]==="down" ? styles.flashDown : null)
                }}
              >
                <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                  <div style={styles.rank}>{idx + 1}</div>
                  <div style={{ overflow: "hidden", textOverflow: "ellipsis" }}>{e.player_id}</div>
                </div>
                <div style={{ display: "flex", gap: 12, alignItems: "baseline" }}>
                  <div style={{ fontWeight: 700 }}>{e.elo}</div>
                  <div style={{ fontSize: 12, opacity: 0.7 }}>W{e.wins}–L{e.losses}</div>
                </div>
              </li>
            ))}
            {(!board || board.entries.length === 0) && (
              <div style={styles.empty}>No entries yet.</div>
            )}
          </ol>
        </section>
      </main>

      {/* Optional: Simple Join/Leave form for testing */}
      <footer style={styles.footer}>
        <JoinLeave setMyPlayerId={setMyPlayerId} afterChange={loadQueue} />
      </footer>
    </div>
  );
}

function JoinLeave({ setMyPlayerId, afterChange }: { setMyPlayerId: (id: string | null) => void; afterChange: () => void }) {
  const [mmr, setMmr] = useState(1500);
  const [ping, setPing] = useState(40);
  const [platform, setPlatform] = useState("pc");
  const [pid, setPid] = useState<string | null>(null);
  const [err, setErr] = useState<string | null>(null);

  const join = async (e: React.FormEvent) => {
    e.preventDefault(); setErr(null);
    try {
      const res = await fetch("/queue/join", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ mmr, ping_ms: ping, platform })
      });
      const out = await res.json();
      if (!res.ok) throw new Error(out?.error || "join failed");
      setPid(out.player_id);
      setMyPlayerId(out.player_id);
      afterChange();
    } catch (e: any) { setErr(e.message); }
  };

  const leave = async () => {
    if (!pid) return; setErr(null);
    try {
      const res = await fetch(`/queue/leave?id=${encodeURIComponent(pid)}`, { method: "DELETE" });
      const out = await res.json();
      if (!res.ok || !out.removed) throw new Error("leave failed");
      setPid(null); setMyPlayerId(null); afterChange();
    } catch (e: any) { setErr(e.message); }
  };

  return (
    <div style={styles.joinBox}>
      <div style={{ display: "flex", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
        <label style={styles.field}>MMR <input type="number" value={mmr} onChange={e => setMmr(parseInt(e.target.value || "0", 10))} style={styles.input} /></label>
        <label style={styles.field}>Ping <input type="number" value={ping} onChange={e => setPing(parseInt(e.target.value || "0", 10))} style={styles.input} /></label>
        <label style={styles.field}>Platform <input value={platform} onChange={e => setPlatform(e.target.value)} style={styles.input} /></label>
        <button onClick={join} disabled={!!pid} style={styles.btnPrimary}>Join</button>
        <button onClick={leave} disabled={!pid} style={styles.btnDefault}>Leave</button>
        {pid && <span style={{ fontSize: 12, opacity: 0.7 }}>player_id: <code>{pid}</code></span>}
      </div>
      {err && <div style={styles.errorInline}>Join/Leave error: {err}</div>}
    </div>
  );
}

// --- Styles ---
const styles: Record<string, React.CSSProperties> = {
  page: { fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, sans-serif", padding: 20, maxWidth: 1400, margin: "0 auto" },
  header: { display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 16, gap: 12 },
  title: { fontSize: 24, fontWeight: 800, margin: 0 },
  subtitle: { margin: 0, opacity: 0.65 },
  actions: { display: "flex", gap: 8 },

  btnPrimary: { padding: "8px 12px", borderRadius: 10, border: "1px solid #1f2937", background: "#111827", color: "white", cursor: "pointer" },
  btnDefault: { padding: "8px 12px", borderRadius: 10, border: "1px solid #d1d5db", background: "white", color: "#111827", cursor: "pointer" },
  btnDanger: { padding: "8px 12px", borderRadius: 10, border: "1px solid #ef4444", background: "#fee2e2", color: "#991b1b", cursor: "pointer" },
  btnTiny: { padding: "4px 8px", borderRadius: 8, border: "1px solid #d1d5db", background: "white", cursor: "pointer", fontSize: 12, marginLeft: 8 },

  error: { background: "#fef2f2", border: "1px solid #fecaca", color: "#991b1b", padding: 12, borderRadius: 10, marginBottom: 16 },
  errorInline: { marginTop: 8, fontSize: 12, color: "#991b1b" },

  columns: { display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 16 },
  card: { border: "1px solid #e5e7eb", borderRadius: 14, padding: 14, background: "white", minHeight: 300 },
  h2: { fontSize: 18, margin: 0, marginBottom: 10, display: "flex", alignItems: "center", justifyContent: "space-between" },
  pill: { background: "#eef2ff", color: "#3730a3", borderRadius: 999, padding: "2px 8px", fontSize: 12, marginLeft: 6 },

  playerCard: { border: "1px solid #f3f4f6", borderRadius: 12, padding: 10, background: "#fafafa" },
  playerCardMine: { background: "#fffbdd", borderColor: "#fde68a" },
  empty: { padding: 12, border: "1px dashed #e5e7eb", borderRadius: 12, textAlign: "center", opacity: 0.7 },

  matchCard: { border: "1px solid #f3f4f6", borderRadius: 12, padding: 10, background: "#fafafa" },
  tag: { background: "#f1f5f9", border: "1px solid #e2e8f0", borderRadius: 8, padding: "2px 6px", fontSize: 12 },

  lbRow: { display: "flex", alignItems: "center", justifyContent: "space-between", padding: "8px 10px", borderBottom: "1px solid #f3f4f6", transition: "background 300ms, box-shadow 300ms" },
  flashUp: { background: "#ecfdf5", boxShadow: "inset 0 0 0 1px #a7f3d0" },
  flashDown: { background: "#fef2f2", boxShadow: "inset 0 0 0 1px #fecaca" },
  rank: { width: 24, height: 24, borderRadius: 999, background: "#eef2ff", color: "#3730a3", display: "grid", placeItems: "center", fontSize: 12, fontWeight: 700 },

  footer: { marginTop: 18, borderTop: "1px solid #e5e7eb", paddingTop: 12 },
  joinBox: { background: "#f8fafc", border: "1px solid #e2e8f0", borderRadius: 12, padding: 12 },
  field: { display: "flex", alignItems: "center", gap: 6, fontSize: 14 },
  input: { padding: "6px 8px", borderRadius: 8, border: "1px solid #d1d5db" }
};
