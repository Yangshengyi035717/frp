export function parsePortRanges(input: string) {
  const parts = input.trim().split(/[,，\n]/)
  if (parts.length > 256) return { error: 'Use at most 256 ranges.' } as const

  const ranges: { start: number; end: number }[] = []
  for (const part of parts) {
    const match = /^(\d{1,5})(?:\s*-\s*(\d{1,5}))?$/.exec(part.trim())
    const start = Number(match?.[1])
    const end = Number(match?.[2] ?? start)
    if (!match || start < 1 || end > 65535 || start > end) {
      return { error: 'Enter ports from 1 to 65535, with each start no greater than its end.' } as const
    }
    if (ranges.some(range => range.start <= end && range.end >= start)) {
      return { error: 'Remove duplicate or overlapping ports.' } as const
    }
    ranges.push({ start, end })
  }

  const value = ranges.map(({ start, end }) => start === end ? String(start) : `${start}-${end}`).join(',')
  const toml = ranges.map(({ start, end }) => start === end
    ? `{ single = ${start} }`
    : `{ start = ${start}, end = ${end} }`).join(', ')
  return { normalized: value, toml, ranges }
}
