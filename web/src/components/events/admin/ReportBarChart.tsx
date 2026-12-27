export interface ReportBarDatum {
  key: string
  label: string
  fullLabel: string
  value: number
}

interface ReportBarChartProps {
  title: string
  description: string
  data: ReportBarDatum[]
  emptyMessage: string
  barClassName?: string
}

const CHART_HEIGHT = 180
const TOP_PADDING = 24
const BOTTOM_PADDING = 36
const BAR_SLOT_WIDTH = 52
const MIN_CHART_WIDTH = 360

function formatShortLabel(label: string, totalItems: number) {
  if (totalItems > 14 && label.length > 5) return label.slice(0, 5)
  return label
}

export function ReportBarChart({
  title,
  description,
  data,
  emptyMessage,
  barClassName = 'fill-teal-600 dark:fill-teal-500',
}: ReportBarChartProps) {
  const maxValue = Math.max(...data.map((item) => item.value), 1)
  const plotHeight = CHART_HEIGHT - TOP_PADDING - BOTTOM_PADDING
  const width = Math.max(data.length * BAR_SLOT_WIDTH, MIN_CHART_WIDTH)
  const slotWidth = data.length > 0 ? width / data.length : BAR_SLOT_WIDTH
  const barWidth = Math.min(Math.max(slotWidth * 0.6, 12), 34)
  const labelStep = data.length > 12 ? Math.ceil(data.length / 8) : 1

  return (
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <div className="mb-3">
        <h3 className="text-sm font-semibold">{title}</h3>
        <p className="text-xs text-muted-foreground">{description}</p>
      </div>
      {data.length === 0 ? (
        <p
          role="status"
          className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground"
        >
          {emptyMessage}
        </p>
      ) : (
        <div className="overflow-x-auto pb-1">
          <svg
            viewBox={`0 0 ${width} ${CHART_HEIGHT}`}
            className="h-44 w-full min-w-[20rem]"
            role="img"
            aria-label={title}
          >
            <line
              x1={0}
              y1={CHART_HEIGHT - BOTTOM_PADDING}
              x2={width}
              y2={CHART_HEIGHT - BOTTOM_PADDING}
              className="stroke-border"
              strokeWidth={1}
            />
            {data.map((item, index) => {
              const barHeight = Math.max(
                (item.value / maxValue) * plotHeight,
                item.value > 0 ? 4 : 0,
              )
              const centerX = slotWidth * index + slotWidth / 2
              const x = centerX - barWidth / 2
              const y = CHART_HEIGHT - BOTTOM_PADDING - barHeight
              const showLabel = index % labelStep === 0 || index === data.length - 1

              return (
                <g key={item.key}>
                  <rect
                    x={x}
                    y={y}
                    width={barWidth}
                    height={barHeight}
                    rx={4}
                    className={barClassName}
                  >
                    <title>
                      {item.fullLabel}: {item.value.toLocaleString('id-ID')}
                    </title>
                  </rect>
                  <text
                    x={centerX}
                    y={Math.max(y - 6, 12)}
                    textAnchor="middle"
                    className="fill-foreground text-[10px] font-medium tabular-nums"
                  >
                    {item.value.toLocaleString('id-ID')}
                  </text>
                  {showLabel && (
                    <text
                      x={centerX}
                      y={CHART_HEIGHT - 14}
                      textAnchor="middle"
                      className="fill-muted-foreground text-[10px]"
                    >
                      {formatShortLabel(item.label, data.length)}
                    </text>
                  )}
                </g>
              )
            })}
          </svg>
        </div>
      )}
    </section>
  )
}
