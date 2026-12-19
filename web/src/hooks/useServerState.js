import { useEffect, useState } from 'react'

// The Go server holds the test state and sends it to every open tab.
export default function useServerState() {
  // state: what the server sent last. connected: is the stream open?
  const [state, setState] = useState({})
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    // EventSource reconnects by itself if the connection drops.
    const source = new EventSource('/api/events')
    source.onopen = () => setConnected(true)
    source.onerror = () => setConnected(false)
    // Every message is the full state, so just replace the old one.
    source.onmessage = (event) => setState(JSON.parse(event.data))
    return () => source.close()
  }, [])

  return [state, connected]
}
