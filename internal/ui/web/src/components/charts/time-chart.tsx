import { curveMonotoneX } from '@visx/curve'
import { scaleLinear } from '@visx/scale'
import { LinePath } from '@visx/shape'
import { memo, useId, useMemo, useState, type KeyboardEvent } from 'react'
import { ChartTooltip, type TooltipRow } from '@/components/charts/chart-tooltip'
import { Swatch } from '@/components/swatch'
import { axisTicks, bucketSpan } from '@/lib/series'
import { useWidth } from '@/lib/use-width'
import { cn } from '@/lib/utils'

export interface Series {
  key: string
  label: string
  color: string
}

export interface TimePoint {
  t: string
  values: Record<string, number>
}

export interface Reading {
  rows: TooltipRow[]
  total?: { label: string; value: string }
}

export type ChartType = 'bar' | 'line'

const PLOT = 288
const TOP = 8
const LEFT = 46 // for the axis labels, or more when they are longer
const CHAR = 6.7 // width of one character of an axis label
const AXIS = 28
const NAMES = 132 // room for the names at the end of the lines
const TIP = 220
const RIM = 5 // beside a highlighted bar
const EDGE = 14 // half a "Now", kept inside the chart

const valueOf = (p: TimePoint, s: Series) => p.values[s.key] ?? 0

interface Scale {
  x: (i: number) => number // the middle of a bucket
  y: (v: number) => number
  band: number
}

const barWidth = (band: number) => Math.max(1, Math.min(band * 0.78, 80))

// The parts of a bar from the bottom up. A small number still shows: 2 px at least, taken from the
// empty space above the bar.
function stack(p: TimePoint, series: Series[], scale: Scale) {
  let top = PLOT
  return series.flatMap((s) => {
    const value = valueOf(p, s)
    if (value === 0) return []
    const height = Math.max(PLOT - scale.y(value), 2)
    top -= height
    return [{ s, y: top, height }]
  })
}

// Marks the bucket under the pointer or the selected one: its column up to the top of the
// chart, a little wider than the bar, or a thin line through the lines.
function Highlight({ type, index, scale }: { type: ChartType; index: number; scale: Scale }) {
  const x = scale.x(index)
  if (type === 'line') {
    return <line x1={x} x2={x} y2={PLOT} stroke="var(--muted-foreground)" strokeOpacity={0.6} />
  }
  const width = barWidth(scale.band)
  const rim = Math.min(RIM, (scale.band - width) / 2)
  return (
    <rect
      x={x - width / 2 - rim}
      width={width + rim * 2}
      height={PLOT}
      className="fill-foreground/20"
    />
  )
}

function Bars({
  points,
  series,
  scale,
  faded,
  selected,
}: {
  points: TimePoint[]
  series: Series[]
  scale: Scale
  faded: (i: number) => boolean
  selected: number | null
}) {
  const width = barWidth(scale.band)
  return points.map((p, i) => {
    const parts = stack(p, series, scale)
    const opacity = selected !== null ? (selected === i ? 1 : 0.35) : faded(i) ? 0.55 : 1
    const x = scale.x(i) - width / 2
    return (
      <g key={p.t} opacity={opacity}>
        {parts.map(({ s, y, height }, n) => {
          const r = n === parts.length - 1 ? Math.min(3, height, width / 2) : 0
          return (
            <path
              key={s.key}
              fill={s.color}
              d={`M${String(x)},${String(y + height)}V${String(y + r)}q0,${String(-r)} ${String(r)},${String(-r)}h${String(width - 2 * r)}q${String(r)},0 ${String(r)},${String(r)}V${String(y + height)}z`}
            />
          )
        })}
      </g>
    )
  })
}

// The first and the last bucket can be incomplete; there the line is faint.
function Lines({
  points,
  series,
  scale,
  from,
  to,
}: {
  points: TimePoint[]
  series: Series[]
  scale: Scale
  from: number
  to: number
}) {
  const id = useId()
  const start = scale.x(from)
  const line = (s: Series) => (
    <LinePath
      key={s.key}
      data={points}
      x={(_, i) => scale.x(i)}
      y={(p) => scale.y(valueOf(p, s))}
      curve={curveMonotoneX}
      stroke={s.color}
      strokeWidth={2}
      strokeLinecap="round"
      fill="none"
    />
  )
  return (
    <>
      <clipPath id={id}>
        <rect x={start} y={-TOP} width={Math.max(0, scale.x(to) - start)} height={PLOT + TOP * 2} />
      </clipPath>
      <g opacity={0.35}>{series.map(line)}</g>
      <g clipPath={`url(#${id})`}>{series.map(line)}</g>
    </>
  )
}

const Marks = memo(function Marks({
  type,
  points,
  series,
  scale,
  partial,
  selected,
}: {
  type: ChartType
  points: TimePoint[]
  series: Series[]
  scale: Scale
  partial: { first: boolean; last: boolean }
  selected: number | null
}) {
  const end = points.length - 1
  return type === 'line' ? (
    <Lines
      points={points}
      series={series}
      scale={scale}
      from={partial.first ? 1 : 0}
      to={partial.last ? end - 1 : end}
    />
  ) : (
    <Bars
      points={points}
      series={series}
      scale={scale}
      selected={selected}
      faded={(i) => (i === 0 && partial.first) || (i === end && partial.last)}
    />
  )
})

// Names at the end of the lines, moved apart where the lines end close together.
function spread(ends: { s: Series; y: number }[]) {
  const GAP = 18
  const sorted = ends.toSorted((a, b) => a.y - b.y)
  let previous = -Infinity
  for (const e of sorted) previous = e.y = Math.max(e.y, previous + GAP)
  let limit = PLOT
  for (const e of sorted.toReversed()) {
    e.y = Math.min(e.y, limit)
    limit = e.y - GAP
  }
  return sorted
}

// Counts or money over time, as stacked bars or lines. The pointer and the arrow keys show one
// bucket at a time; Enter or a click picks it, when the caller can do something with it.
export function TimeChart({
  label,
  points,
  series,
  type,
  bucketSeconds,
  range,
  live,
  zone,
  format,
  axisFormat = format,
  whole = false,
  selected = null,
  onPick,
  pickHint,
  describe,
  limit,
  ahead = 0,
  empty,
}: {
  label: string
  points: TimePoint[]
  series: Series[]
  type: ChartType
  bucketSeconds: number
  range: { from: Date; to: Date }
  live: boolean // the range ends now
  zone: string
  format: (value: number) => string
  axisFormat?: (value: number, top: number) => string // shorter, where the axis has little room
  whole?: boolean // only whole numbers make sense on the axis
  selected?: number | null
  onPick?: (index: number) => void
  pickHint?: string
  // More detail about a bucket than the series have; the default lists the series.
  describe?: (index: number) => Reading | undefined
  limit?: { label: string; value: number } // a line the total should stay under
  ahead?: number // how many points at the end are still to come
  empty: string
}) {
  const [box, width] = useWidth<HTMLDivElement>()
  const [active, setActive] = useState<number | null>(null)
  const [spoken, setSpoken] = useState('')

  const named = type === 'line' && series.length > 1 && width >= 640
  const total = (p: TimePoint) => series.reduce((sum, s) => sum + valueOf(p, s), 0)

  const line = (limit?.value ?? 0) * 1.1 // room for its label
  const { y, ticks } = useMemo(() => {
    const top = Math.max(
      line,
      ...points.map((p) =>
        type === 'line'
          ? Math.max(...series.map((s) => valueOf(p, s)))
          : series.reduce((sum, s) => sum + valueOf(p, s), 0),
      ),
      0,
    )
    const max = top > 0 ? top : 1
    const y = scaleLinear<number>({ domain: [0, max], range: [PLOT, 0] }).nice(4)
    return { y, ticks: y.ticks(4).filter((v) => !whole || Number.isInteger(v)) }
  }, [points, series, type, whole, line])

  const names = ticks.map((v) => axisFormat(v, ticks.at(-1) ?? 0))
  const left = Math.max(LEFT, Math.ceil(Math.max(0, ...names.map((n) => n.length)) * CHAR) + 10)
  const plot = Math.max(80, width - left - (named ? NAMES : 0))
  const count = Math.max(1, points.length)
  const band = plot / count
  const scale = useMemo(
    () => ({ x: (i: number) => (i + 0.5) * band, y: (v: number) => y(v), band }),
    [y, band],
  )

  const partial = useMemo(() => {
    const start = Date.parse(points[0]?.t ?? '')
    const last = Date.parse(points.at(-1 - ahead)?.t ?? '') + bucketSeconds * 1000
    return { first: start < range.from.getTime(), last: last > range.to.getTime() }
  }, [points, bucketSeconds, range, ahead])

  const span = (p: TimePoint) => bucketSpan(new Date(p.t), bucketSeconds, zone)

  const quiet = points.every((p) => total(p) === 0)
  const shown = active !== null ? points[active] : undefined

  const read = (p: TimePoint, i: number): Reading =>
    describe?.(i) ?? {
      rows: series
        .filter((s) => valueOf(p, s) > 0 || series.length <= 3)
        .map((s) => ({ ...s, value: format(valueOf(p, s)) })),
      total: series.length > 1 ? { label: 'Total', value: format(total(p)) } : undefined,
    }

  const onKeyDown = (e: KeyboardEvent) => {
    const end = points.length - 1 - ahead
    const at = active ?? selected ?? end + 1
    const next = { ArrowLeft: at - 1, ArrowRight: at + 1, Home: 0, End: end }[e.key]
    if (next !== undefined) {
      e.preventDefault()
      const i = Math.min(end, Math.max(0, next))
      const p = points[i]
      if (!p) return
      setActive(i)
      const said = read(p, i)
      const parts = said.rows.map((r) => [r.code, r.label, r.value].filter(Boolean).join(' '))
      if (said.total) parts.push(`${said.total.label} ${said.total.value}`)
      setSpoken(`${span(p)}: ${parts.join(', ')}`)
    } else if ((e.key === 'Enter' || e.key === ' ') && active !== null && onPick) {
      e.preventDefault()
      onPick(active)
    } else if (e.key === 'Escape') setActive(null)
  }

  return (
    <div ref={box} className="flex min-w-0 flex-col gap-2">
      <div
        role="group"
        tabIndex={0}
        aria-label={`${label}. Use the arrow keys to read each interval.`}
        onKeyDown={onKeyDown}
        onBlur={() => {
          setActive(null)
        }}
        className="relative rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-4 focus-visible:ring-offset-card"
      >
        <span aria-live="polite" className="sr-only">
          {spoken}
        </span>
        <svg
          width={width}
          height={TOP + PLOT + AXIS}
          className="block max-w-full"
          aria-hidden
          onPointerLeave={() => {
            setActive(null)
          }}
          onPointerMove={(e) => {
            const start = e.currentTarget.getBoundingClientRect().left + left
            const i = Math.floor((e.clientX - start) / band)
            setActive(i >= 0 && i < points.length - ahead ? i : null)
          }}
          onClick={(e) => {
            const start = e.currentTarget.getBoundingClientRect().left + left
            const i = Math.floor((e.clientX - start) / band)
            if (i >= 0 && i < points.length - ahead) onPick?.(i)
          }}
          cursor={onPick && active !== null ? 'pointer' : undefined}
        >
          <g transform={`translate(${String(left)},${String(TOP)})`}>
            {ticks.map((v, i) => (
              <g key={v} transform={`translate(0,${String(scale.y(v))})`}>
                {v > 0 && <line x2={plot} stroke="var(--border)" strokeOpacity={0.7} />}
                <text
                  x={-10}
                  dy="0.32em"
                  textAnchor="end"
                  className="fill-muted-foreground font-mono text-2xs"
                >
                  {names[i]}
                </text>
              </g>
            ))}
            {[...new Set([selected, active])].map(
              (i) => i !== null && <Highlight key={i} type={type} index={i} scale={scale} />,
            )}
            <Marks
              type={type}
              points={points}
              series={series}
              scale={scale}
              partial={partial}
              selected={selected}
            />
            {limit && (
              <g transform={`translate(0,${String(scale.y(limit.value))})`}>
                <line x2={plot} stroke="var(--foreground)" strokeDasharray="6 4" />
                <text
                  x={plot}
                  y={-7}
                  textAnchor="end"
                  className="fill-foreground text-xs font-semibold"
                >
                  {limit.label}
                </text>
              </g>
            )}
            {type === 'line' &&
              shown &&
              active !== null &&
              series.map((s) => (
                <circle
                  key={s.key}
                  cx={scale.x(active)}
                  cy={scale.y(valueOf(shown, s))}
                  r={5}
                  fill={s.color}
                  stroke="var(--card)"
                  strokeWidth={2}
                />
              ))}
            <path
              d={`M0,0V${String(PLOT)}H${String(plot)}`}
              fill="none"
              stroke="var(--muted-foreground)"
              strokeOpacity={0.6}
            />
            {axisTicks(
              points.map((p) => p.t),
              bucketSeconds,
              zone,
              band,
              live,
              points.length - 1 - ahead,
            ).map((tick) => (
              <g
                key={tick.index}
                transform={`translate(${String(scale.x(tick.index))},${String(PLOT)})`}
              >
                <line y2={4} stroke="var(--muted-foreground)" strokeOpacity={0.6} />
                <text
                  y={20}
                  x={Math.min(0, plot - scale.x(tick.index) - EDGE)}
                  textAnchor="middle"
                  className={cn(
                    'font-mono text-2xs',
                    tick.strong ? 'fill-foreground font-semibold' : 'fill-muted-foreground',
                  )}
                >
                  {tick.label}
                </text>
              </g>
            ))}
            {named &&
              spread(
                series.map((s) => ({
                  s,
                  y: scale.y(valueOf(points.at(-1) ?? { t: '', values: {} }, s)),
                })),
              ).map(({ s, y }) => (
                <g key={s.key} transform={`translate(${String(plot + 8)},${String(y)})`}>
                  <rect y={-4} width={8} height={8} rx={2} fill={s.color} />
                  <text x={14} dy="0.35em" className="fill-foreground text-xs">
                    {s.label.length > 17 ? `${s.label.slice(0, 16)}…` : s.label}
                  </text>
                </g>
              ))}
          </g>
        </svg>

        {quiet && (
          <p className="absolute inset-x-0 top-1/2 -translate-y-1/2 text-center text-sm text-muted-foreground">
            {empty}
          </p>
        )}
        {shown && active !== null && !quiet && (
          <div
            className="pointer-events-none absolute top-2 z-20 transition-[left] duration-120 ease-calm motion-reduce:transition-none"
            style={{
              left: Math.min(
                Math.max(
                  0,
                  active < points.length / 2
                    ? left + (active + 1) * band + 8
                    : left + active * band - TIP - 8,
                ),
                Math.max(0, width - TIP),
              ),
            }}
          >
            <ChartTooltip title={span(shown)} {...read(shown, active)} hint={onPick && pickHint} />
          </div>
        )}
      </div>

      {type === 'line' && series.length > 1 && !named && (
        <ul className="flex flex-wrap gap-x-4 gap-y-1 pl-[46px] text-xs">
          {series.map((s) => (
            <li key={s.key} className="flex items-center gap-1.5">
              <Swatch color={s.color} />
              {s.label}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

// The same frame as the chart, so nothing moves when the data arrives.
export function TimeChartSkeleton() {
  return (
    <div aria-hidden className="flex h-[324px] items-end gap-[1.2%] pt-2 pb-7 pl-[46px]">
      {[58, 78, 70, 62, 80, 66, 52, 60, 74, 68, 56, 72, 82, 64, 54, 76, 60, 70].map((h, i) => (
        <div
          key={i}
          className="flex-1 animate-pulse rounded-t-[3px] bg-skeleton"
          style={{ height: `${String(h)}%` }}
        />
      ))}
    </div>
  )
}
