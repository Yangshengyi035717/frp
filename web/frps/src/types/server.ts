export interface ServerInfo {
  version: string
  config: ServerInfoConfig
  status: ServerInfoStatus
}

export interface ServerInfoConfig {
  bindPort: number
  vhostHTTPPort: number
  vhostHTTPSPort: number
  tcpmuxHTTPConnectPort: number
  kcpBindPort: number
  quicBindPort: number
  subdomainHost: string
  maxPoolCount: number
  maxPortsPerClient: number
  heartbeatTimeout: number
  allowPortsStr: string
  autoAssignPortsOnly?: boolean
  tlsForce: boolean
}

export interface ServerInfoStatus {
  totalTrafficIn: number
  totalTrafficOut: number
  curConns: number
  clientCounts: number
  proxyTypeCount: Record<string, number>
}

export interface ActivePortPolicy {
  allowPortsStr: string
  autoAssignPortsOnly: boolean
}

export interface PortPolicyUpdate extends ActivePortPolicy {
  revision: string
}

export interface PortPolicy extends PortPolicyUpdate {
  editable: boolean
  pendingRestart: boolean
  hotReload?: boolean
  activeAllowPortsStr?: string
  activeAutoAssignPortsOnly?: boolean
  readOnlyReason?: 'auth' | 'config'
}

export const tunnelProtocols = ['tcp', 'udp', 'http', 'https', 'tcpmux', 'stcp', 'sudp', 'xtcp'] as const
export type TunnelProtocol = typeof tunnelProtocols[number]

export interface TunnelRequest {
  type: TunnelProtocol
  remotePort?: number
  domain?: string
  path?: string
  serviceName?: string
  disabled?: boolean
}

export interface Tunnel extends TunnelRequest {
  id: string
  allowed: boolean
  active?: boolean
  portConflict?: boolean
}

export interface IssuedTunnel extends TunnelRequest {
  id: string
  key: string
  visitorKey?: string
}

export interface TunnelList extends ActivePortPolicy {
  enabled: boolean
  editable: boolean
  disabledTypes?: TunnelProtocol[]
  entryPorts?: Partial<Record<TunnelProtocol, number>>
  tunnels: Tunnel[]
}
