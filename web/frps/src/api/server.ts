import { http } from './http'
import type { PortPolicy, PortPolicyUpdate, ServerInfo } from '../types/server'

export const getServerInfo = () => {
  return http.getV2<ServerInfo>('../api/v2/system/info')
}

const portPolicyURL = '../api/v2/system/port-policy'
export const getPortPolicy = () => http.getV2<PortPolicy>(portPolicyURL)
export const savePortPolicy = (policy: PortPolicyUpdate) =>
  http.postV2<PortPolicy>(portPolicyURL, policy)
