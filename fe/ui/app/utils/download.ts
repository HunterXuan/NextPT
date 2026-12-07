export function downloadBlob(blob: Blob, filename: string) {
  const href = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = href
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(href)
}

export function fallbackTorrentFilename(torrent: { id: number; name?: string | null }) {
  const name = (torrent.name || `torrent-${torrent.id}`).replace(/[\\/:*?"<>|]+/g, '_').trim()
  return `${name || `torrent-${torrent.id}`}.torrent`
}
