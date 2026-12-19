import { useEffect, useState } from 'react'

// Glides towards the target on every frame, so numbers do not jump.
export default function useSmooth(target) {
  const [value, setValue] = useState(target)

  useEffect(() => {
    let last = performance.now()
    let frame = requestAnimationFrame(function tick(now) {
      // Move part of the remaining distance, based on the time since the last frame.
      const step = 1 - Math.exp(-Math.max(now - last, 0) / 180)
      last = now
      setValue((v) => (Math.abs(target - v) < 0.01 ? target : v + (target - v) * step))
      frame = requestAnimationFrame(tick)
    })
    // Stop the old animation when the target changes.
    return () => cancelAnimationFrame(frame)
  }, [target])

  return value
}
