import { useState } from 'react'
import Card from './components/Card'
import Gauge from './components/Gauge'
import SystemPanel from './components/SystemPanel'
import useServerState from './hooks/useServerState'

// Message shown for each stage sent by the Go server.
const LABELS = {
  finding: 'Best server dhoondh rahe hain...',
  download: 'Download test chal raha hai...',
  upload: 'Upload test chal raha hai...',
}

// The whole screen. It only displays what the Go server reports.
export default function App() {
  const [{ running, stage, mbps, result, error: testError, info, system }, connected] = useServerState()
  const [startError, setStartError] = useState('')
  const error = startError || testError

  // Only sends the command. The new state comes through useServerState.
  async function post(path) {
    setStartError('')
    try {
      const res = await fetch(path, { method: 'POST' })
      if (!res.ok) setStartError(`Server error ${res.status}`)
    } catch (err) {
      setStartError(err.message)
    }
  }

  // A speed card shows the live value while testing, then the final result.
  function speed(name) {
    if (stage === name) return mbps
    if (result?.[`${name}_success`]) return result[`${name}_mbps`]
    // total_duration is only set on the final result.
    return result?.total_duration ? 'FAILED' : '–'
  }

  const status = connected ? LABELS[stage] : 'Server se connect ho rahe hain...'

  return (
    <main className="mx-auto w-full max-w-2xl px-4 py-8 sm:py-12">
      <header className="flex items-center justify-between">
        <h1 className="text-xl font-semibold tracking-tight">
          <span className="text-cyan-400">⚡</span> Server Speedtest
        </h1>
        <span className="flex items-center gap-2 rounded-full border border-white/10 px-3 py-1 text-xs text-slate-400">
          <span className={`size-2 rounded-full ${connected ? 'bg-emerald-400' : 'animate-pulse bg-amber-400'}`} />
          {connected ? 'Online' : 'Offline'}
        </span>
      </header>

      <Gauge running={running} stage={stage} mbps={mbps} disabled={running || !connected} onStart={() => post('/api/speedtest')} />

      <p role="status" className="min-h-6 text-center text-sm text-slate-400">{status}</p>
      {error && (
        <p role="alert" className="mt-3 rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-2 text-center text-sm text-red-300">
          {error}
        </p>
      )}

      <div className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Card title="Download" value={speed('download')} unit="Mbps" accent="text-cyan-300" active={stage === 'download'} />
        <Card title="Upload" value={speed('upload')} unit="Mbps" accent="text-violet-300" active={stage === 'upload'} />
        <Card title="Ping" value={result?.ping_ms ?? '–'} unit="ms" accent="text-emerald-300" />
        <Card title="Jitter" value={result?.jitter_ms ?? '–'} unit="ms" accent="text-amber-300" />
      </div>

      {/* Always rendered, so the page does not shift when the server is known. */}
      <p className="mt-3 min-h-5 text-center text-xs text-slate-500">
        {result && `Test server: ${result.server} (${result.sponsor})`}
      </p>

      {/* Offered once there is something old to clear. */}
      {!running && (result || error) && (
        <div className="mt-3 text-center">
          <button
            onClick={() => post('/api/reset')}
            disabled={!connected}
            className="cursor-pointer rounded-full border border-white/15 px-5 py-2 text-sm text-slate-300 transition hover:bg-white/10 focus-visible:outline-2 focus-visible:outline-cyan-400 disabled:cursor-default disabled:opacity-50"
          >
            ↺ Reset
          </button>
        </div>
      )}

      {/* Old numbers are hidden while the connection is down. */}
      {connected && <SystemPanel info={info} system={system} />}
    </main>
  )
}
