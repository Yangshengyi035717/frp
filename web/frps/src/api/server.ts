import { http } from './http'
import type { IssuedTunnel, PortPolicy, PortPolicyUpdate, ServerInfo, TunnelList, TunnelRequest } from '../types/server'

export const getServerInfo = () => {
  return http.getV2<ServerInfo>('../api/v2/system/info')
}

const portPolicyURL = '../api/v2/system/port-policy'
export const getPortPolicy = () => http.getV2<PortPolicy>(portPolicyURL)
export const savePortPolicy = (policy: PortPolicyUpdate) =>
  http.postV2<PortPolicy>(portPolicyURL, policy)

const tunnelURL = '../api/v2/system/tunnels'
export const getTunnels = () => http.getV2<TunnelList>(tunnelURL)
export const createTunnel = (request: TunnelRequest) => http.postV2<IssuedTunnel>(tunnelURL, request)
export const revokeTunnel = (id: string) => http.deleteV2<void>(tunnelURL + '/' + encodeURIComponent(id))
export const updateTunnel = (id: string, request: TunnelRequest) =>
  http.putV2<TunnelRequest>(tunnelURL + '/' + encodeURIComponent(id), request)
export const setTunnelPolicy = (disabledTypes: TunnelRequest['type'][]) =>
  http.putV2<void>(tunnelURL, { disabledTypes })
