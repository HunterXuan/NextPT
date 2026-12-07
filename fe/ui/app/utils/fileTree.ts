import type { TorrentFileItem } from '~/composables/useCatalogTorrents'

export const FILE_TREE_ROOT_ID = 'dir:/'

export interface FileTreeNode {
  id: string
  name: string
  path: string
  type: 'directory' | 'file'
  size: number
  fileCount: number
  children: FileTreeNode[]
}

export interface FileTreeRow {
  node: FileTreeNode
  depth: number
}

function normalizeFilePath(path: string) {
  return String(path || '').replace(/\\/g, '/').replace(/^\/+|\/+$/g, '')
}

function sortFileTree(nodes: FileTreeNode[], locale: string) {
  nodes.sort((a, b) => {
    if (a.type !== b.type) return a.type === 'directory' ? -1 : 1
    return a.name.localeCompare(b.name, locale, { numeric: true, sensitivity: 'base' })
  })

  for (const node of nodes) {
    if (node.children.length > 0) sortFileTree(node.children, locale)
  }
}

export function buildFileTree(items: TorrentFileItem[], rootLabel: string, locale: string): FileTreeNode[] {
  const roots: FileTreeNode[] = []
  const nodeMap = new Map<string, FileTreeNode>()

  for (const item of items) {
    const parts = normalizeFilePath(item.path).split('/').filter(Boolean)
    if (parts.length === 0) continue

    let siblings = roots
    let path = ''

    for (const [index, name] of parts.entries()) {
      const isFile = index === parts.length - 1
      path = path ? `${path}/${name}` : name
      const id = `${isFile ? 'file' : 'dir'}:${path}`
      let node = nodeMap.get(id)

      if (!node) {
        node = {
          id,
          name,
          path,
          type: isFile ? 'file' : 'directory',
          size: 0,
          fileCount: 0,
          children: []
        }
        nodeMap.set(id, node)
        siblings.push(node)
      }

      if (isFile) {
        node.size = Number(item.size || 0)
        node.fileCount = 1
      } else {
        node.size += Number(item.size || 0)
        node.fileCount += 1
        siblings = node.children
      }
    }
  }

  sortFileTree(roots, locale)
  if (roots.length === 0) return roots

  return [{
    id: FILE_TREE_ROOT_ID,
    name: rootLabel,
    path: '',
    type: 'directory',
    size: roots.reduce((sum, node) => sum + node.size, 0),
    fileCount: roots.reduce((sum, node) => sum + node.fileCount, 0),
    children: roots
  }]
}

export function buildFileTreePlaceholder(
  torrent: { fileCount: number; size: number } | null | undefined,
  rootLabel: string
): FileTreeNode[] {
  if (!torrent || torrent.fileCount <= 0) return []

  return [{
    id: FILE_TREE_ROOT_ID,
    name: rootLabel,
    path: '',
    type: 'directory',
    size: torrent.size,
    fileCount: torrent.fileCount,
    children: []
  }]
}

export function collectFileTreeDirectoryIds(nodes: FileTreeNode[]): string[] {
  const ids: string[] = []
  for (const node of nodes) {
    if (node.type === 'directory') {
      ids.push(node.id)
      ids.push(...collectFileTreeDirectoryIds(node.children))
    }
  }
  return ids
}

export function flattenFileTree(nodes: FileTreeNode[], expandedIds: Set<string>, depth = 0): FileTreeRow[] {
  const rows: FileTreeRow[] = []
  for (const node of nodes) {
    rows.push({ node, depth })
    if (node.type === 'directory' && expandedIds.has(node.id)) {
      rows.push(...flattenFileTree(node.children, expandedIds, depth + 1))
    }
  }
  return rows
}
