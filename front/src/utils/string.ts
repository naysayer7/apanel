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
  if (bytes < 1024) return Math.round(bytes) + ' B'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return +(bytes / 1024 ** i).toFixed(2) + ' ' + ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB'][i]
}
