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
  if (bytes === 0) return '0.00B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return padRight((bytes / Math.pow(k, i)).toFixed(2), 6) + sizes[i]
}
