import Card from './Card'

function uptime(seconds) {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return `${days}d ${hours}h ${minutes}m`
}

// A labelled bar for a value between 0 and 100 percent. It turns red above 85.
function Meter({ label, percent, detail }) {
  return (
    <div>
      <div className="flex justify-between text-sm">
        <span className="text-slate-300">{label}</span>
        <span className="text-slate-400 tabular-nums">{detail}</span>
      </div>
      <div
        role="meter"
        aria-label={label}
        aria-valuemin="0"
        aria-valuemax="100"
        aria-valuenow={percent}
        className="mt-1.5 h-2 overflow-hidden rounded-full bg-white/10"
      >
        <div
          className={`h-full rounded-full transition-[width] duration-700 ${percent > 85 ? 'bg-red-400' : 'bg-cyan-400'}`}
          style={{ width: `${percent}%` }}
        />
      </div>
    </div>
  )
}

// Live metrics of the machine the Go server runs on.
export default function SystemPanel({ info, system }) {
  if (!system) return <p className="mt-8 text-center text-sm text-slate-500">System metrics aa rahe hain...</p>

  return (
    <section className="mt-8 rounded-2xl border border-white/10 bg-white/5 p-5">
      <div className="flex items-baseline justify-between gap-3">
        <h2 className="text-lg font-semibold">{info?.Hostname ?? 'Server'}</h2>
        <span className="text-xs text-slate-500">Uptime {uptime(system.UptimeSeconds)}</span>
      </div>
      {info && (
        <p className="mt-1 text-xs leading-5 text-slate-500">
          {info.Distro} · {info.Kernel}
          <br />
          {info.CPUModel} · {info.CPUPhysicalCores} cores / {info.CPUCores} threads
        </p>
      )}

      <div className="mt-4 space-y-4">
        <Meter label="CPU" percent={system.CPUUsagePct} detail={`${system.CPUUsagePct.toFixed(1)}%`} />
        <Meter label="Memory" percent={system.MemUsedPct} detail={`${system.MemUsedGB} / ${info?.MemTotalGB} GB`} />
        <Meter label="Disk" percent={system.DiskUsedPct} detail={`${system.DiskUsedGB} / ${info?.TotalDiskGB} GB`} />
      </div>

      <div className="mt-5 grid grid-cols-2 gap-3">
        <Card title="Network In" value={system.NetInMbps} unit="Mbps" accent="text-cyan-300" />
        <Card title="Network Out" value={system.NetOutMbps} unit="Mbps" accent="text-violet-300" />
      </div>
    </section>
  )
}
