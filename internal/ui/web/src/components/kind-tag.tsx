import { Tag } from '@/components/tag'
import { kindLabel } from '@/lib/request-kind'

export function KindTag({ kind }: { kind: string }) {
  return <Tag>{kindLabel(kind)}</Tag>
}
