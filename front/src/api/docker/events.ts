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
