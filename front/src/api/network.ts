import { get } from './client'

export interface NetworkInterface {
  name: string
  mtu: number
  mac: string
  /** CIDR notation, e.g. "192.168.1.2/24" */
  addrs: string[]
  up: boolean
  loopback: boolean
  /** Bridges, veth pairs, tunnels... interfaces without a backing device */
  virtual: boolean
  rxBytes: number
  txBytes: number
  rxPackets: number
  txPackets: number
  rxErrors: number
  txErrors: number
  rxDropped: number
  txDropped: number
  /** Bytes per second over the last minute, one per second, the last one is the current rate */
  rxRate: number[]
  txRate: number[]
}

export type SocketState =
  | 'LISTEN'
  | 'UNCONN'
  | 'ESTAB'
  | 'SYN-SENT'
  | 'SYN-RECV'
  | 'FIN-WAIT-1'
  | 'FIN-WAIT-2'
  | 'TIME-WAIT'
  | 'CLOSE'
  | 'CLOSE-WAIT'
  | 'LAST-ACK'
  | 'CLOSING'

export interface Socket {
  protocol: 'tcp' | 'udp'
  family: 4 | 6
  state: SocketState
  localAddr: string
  localPort: number
  remoteAddr: string
  remotePort: number
  recvQ: number
  sendQ: number
  uid: number
  user: string
  inode: number
  /** 0 if unknown: processes of other users are only visible when the server runs as root */
  pid: number
  process?: string
}

export async function getNetworkInterfaces(): Promise<NetworkInterface[]> {
  return (await get('/network/interfaces')) as NetworkInterface[]
}

export async function getSockets(): Promise<Socket[]> {
  return (await get('/network/sockets')) as Socket[]
}
