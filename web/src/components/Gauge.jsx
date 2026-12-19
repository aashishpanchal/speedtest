import useSmooth from '../hooks/useSmooth'

const RADIUS = 104
const CIRCUMFERENCE = 2 * Math.PI * RADIUS

// How full the ring is. A log scale keeps both 10 and 500 Mbps readable.
const fill = (mbps) => Math.min(Math.log10(1 + mbps) / Math.log10(1001), 1)

// The big round start button, with a ring that follows the live speed.
export default function Gauge({ running, stage, mbps, disabled, onStart }) {
  const measuring = stage === 'download' || stage === 'upload'
  const speed = useSmooth(measuring ? mbps : 0)
  const finding = running && !measuring

  return (
    <div className="relative mx-auto my-8 size-60">
      <svg viewBox="0 0 240 240" className={`size-full -rotate-90 ${finding ? 'animate-spin' : ''}`} aria-hidden="true">
        <circle cx="120" cy="120" r={RADIUS} fill="none" strokeWidth="12" className="stroke-white/10" />
        <circle
          cx="120"
          cy="120"
          r={RADIUS}
          fill="none"
          strokeWidth="12"
          strokeLinecap="round"
          strokeDasharray={CIRCUMFERENCE}
          // While searching for a server, a short arc spins instead.
          strokeDashoffset={CIRCUMFERENCE * (1 - (finding ? 0.2 : fill(speed)))}
          className={stage === 'upload' ? 'stroke-violet-400' : 'stroke-cyan-400'}
        />
      </svg>

      <button
        onClick={onStart}
        disabled={disabled}
        className="absolute inset-5 flex cursor-pointer flex-col items-center justify-center rounded-full bg-slate-900 transition hover:bg-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-400 disabled:cursor-default disabled:hover:bg-slate-900"
      >
        {measuring ? (
          <>
            <span className="text-4xl font-bold tabular-nums">{speed.toFixed(1)}</span>
            <span className="mt-1 text-sm text-slate-400">Mbps · {stage}</span>
          </>
        ) : (
          <>
            <span className={`text-3xl font-bold tracking-widest ${disabled ? 'text-slate-500' : 'text-cyan-300'}`}>
              {running ? '...' : 'START'}
            </span>
            <span className="mt-1 text-sm text-slate-400">{running ? 'Testing' : 'speed test'}</span>
          </>
        )}
      </button>
    </div>
  )
}
