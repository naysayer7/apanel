import { get } from './client'

/** Values are in °C, RPM, V, A, W, J, Hz and % respectively */
export type SensorType =
  'temperature' | 'fan' | 'voltage' | 'current' | 'power' | 'energy' | 'frequency' | 'humidity'

export interface Sensor {
  /** sysfs prefix, e.g. "temp1" */
  id: string
  type: SensorType
  label?: string
  value: number
  /** Limits, absent when the chip doesn't report them */
  min?: number
  max?: number
  critical?: number
  /** The chip reports the value is out of its limits */
  alarm?: boolean
}

export interface SensorChip {
  /** Driver name, e.g. "k10temp", "nvme", "amdgpu" */
  name: string
  /** Device the chip belongs to, e.g. "nvme0" */
  device?: string
  /**
   * For batteries: "Charging", "Discharging", "Full", "Not charging"...
   * Their power and current are negative while discharging.
   */
  batteryStatus?: string
  sensors: Sensor[]
}

export async function getSensors(): Promise<SensorChip[]> {
  return (await get('/sensors')) as SensorChip[]
}
