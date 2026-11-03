export function padLeft(str: string, length: number, char: string = ' '): string {
  if (str.length >= length) {
    return str
  }
  return char.repeat(length - str.length) + str
}

export function padRight(str: string, length: number, char: string = ' '): string {
  if (str.length >= length) {
    return str
  }
  return str + char.repeat(length - str.length)
}

export function formatBytes(bytes: number): string {
  // Below 1 the logarithm is negative and has no unit
  if (bytes < 1) return bytes.toFixed(2) + 'B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + sizes[i]
}
