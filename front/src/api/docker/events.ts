export interface Message {
  type: Type
  action: string
  actor: Actor
  scope?: string
  time?: number
  timeNano?: number
}

export interface Actor {
  id: string
  attributes: Record<string, string>
}

export type Type =
  | 'builder'
  | 'config'
  | 'container'
  | 'daemon'
  | 'image'
  | 'network'
  | 'node'
  | 'plugin'
  | 'secret'
  | 'service'
  | 'volume'

export type Action =
  | 'create'
  | 'start'
  | 'restart'
  | 'stop'
  | 'checkpoint'
  | 'pause'
  | 'unpause'
  | 'attach'
  | 'detach'
  | 'resize'
  | 'update'
  | 'rename'
  | 'kill'
  | 'die'
  | 'oom'
  | 'destroy'
  | 'remove'
  | 'commit'
  | 'top'
  | 'copy'
  | 'archive-path'
  | 'extract-to-dir'
  | 'export'
  | 'import'
  | 'save'
  | 'load'
  | 'tag'
  | 'untag'
  | 'push'
  | 'pull'
  | 'prune'
  | 'delete'
  | 'enable'
  | 'disable'
  | 'connect'
  | 'disconnect'
  | 'reload'
  | 'mount'
  | 'unmount'
  | 'exec_create'
  | 'exec_start'
  | 'exec_die'
  | 'exec_detach'
  | 'health_status'
  | 'health_status: running'
  | 'health_status: healthy'
  | 'health_status: unhealthy'

export type Listener = (message: Message) => void

const RECONNECT_DELAY = 2000

const listeners = new Set<Listener>()
let webSocket: WebSocket | null = null
let reconnectTimeout: number | undefined

/**
 * Listens to Docker events. All listeners share one WebSocket, which stays open while there is at least one.
 * Returns a function that removes the listener.
 */
export function subscribeDockerEvents(listener: Listener): () => void {
  listeners.add(listener)
  connect()
  return () => {
    listeners.delete(listener)
    if (listeners.size === 0) disconnect()
  }
}

function connect() {
  if (webSocket) return

  const ws = new WebSocket('/api/docker/events')
  webSocket = ws

  ws.addEventListener('error', (error) => {
    console.error('Docker events WebSocket error:', error)
  })

  ws.addEventListener('close', () => {
    if (webSocket !== ws) return
    webSocket = null
    // Events may have been missed while disconnected, so listeners get a synthetic event to resync
    reconnectTimeout = window.setTimeout(() => {
      reconnectTimeout = undefined
      if (listeners.size === 0) return
      connect()
      notify({ type: 'daemon', action: 'reconnect', actor: { id: '', attributes: {} } })
    }, RECONNECT_DELAY)
  })

  ws.addEventListener('message', (event) => {
    notify(JSON.parse(event.data))
  })
}

function disconnect() {
  clearTimeout(reconnectTimeout)
  reconnectTimeout = undefined
  const ws = webSocket
  webSocket = null
  ws?.close()
}

function notify(message: Message) {
  for (const listener of listeners) listener(message)
}
