import useSmooth from '../hooks/useSmooth'

// value is a number, or a text such as '–' or 'FAILED'.
export default function Card({ title, value, unit, accent, active }) {
  const isNumber = typeof value === 'number'
  // Hooks must run every time, so text values animate a dummy 0.
  const smooth = useSmooth(isNumber ? value : 0)
  const color = value === 'FAILED' ? 'text-red-400' : accent

  return (
    <div
      className={`rounded-2xl border p-4 transition ${
        active ? 'border-cyan-400/60 bg-cyan-400/10 shadow-lg shadow-cyan-500/20' : 'border-white/10 bg-white/5'
      }`}
    >
      <p className="text-xs font-medium tracking-wide text-slate-400 uppercase">{title}</p>
      <p className={`mt-1 text-2xl font-semibold tabular-nums ${color}`}>
        {isNumber ? smooth.toFixed(2) : value}
      </p>
      <p className="text-xs text-slate-500">{unit}</p>
    </div>
  )
}
