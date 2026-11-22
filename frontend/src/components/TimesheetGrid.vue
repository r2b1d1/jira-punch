<template>
  <v-card ref="cardRef" flat border class="grid-card">
    <AgGridVue
      class="ag-theme-timesheet"
      dom-layout="autoHeight"
      :theme="agTheme"
      :row-data="rowData"
      :column-defs="columnDefs"
      :context="context"
      :animate-rows="false"
      :suppress-cell-focus="true"
      :header-height="56"
      :row-height="40"
      @grid-ready="onGridReady"
      @grid-size-changed="onGridSizeChanged"
      @column-resized="onColumnResized"
    />
  </v-card>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { AgGridVue } from 'ag-grid-vue3'
import { AllCommunityModule, ModuleRegistry, themeQuartz, colorSchemeDark } from 'ag-grid-community'
import { getPeriodDays, isWeekend, toISODate } from '../utils/period'
import { translate } from '../i18n/labels'
import { getHolidays } from '../utils/holidays'
import { formatHoursInUnit } from '../utils/units'
import { OpenIssueInBrowser } from '../../wailsjs/go/main/App'
import IssueCellRenderer from './grid/IssueCellRenderer.vue'
import DayCellRenderer from './grid/DayCellRenderer.vue'

ModuleRegistry.registerModules([AllCommunityModule])

const props = defineProps({
  periodType: {
    type: String,
    default: 'week',
    validator: (v) => ['week', 'month', 'custom'].includes(v),
  },
  referenceDate: {
    type: [String, Date],
    default: () => new Date(),
  },
  rangeStart: { type: [String, Date], default: null },
  rangeEnd: { type: [String, Date], default: null },
  locale: { type: String, default: 'en' },
  theme: { type: String, default: 'light' },
  unit: { type: String, default: 'hours' },
  holidayCountry: { type: String, default: '' },
  rows: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['open-log'])

const cardRef = ref(null)
const gridApi = ref(null)
const userResizedIssue = ref(false)
let isApplyingFit = false
let lastCardWidth = 0
let resizeObserver = null
let rafId = null
let cardElForListeners = null

function t(key) {
  return translate(props.locale, key)
}

function capitalize(s) {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

const rawDays = computed(() =>
  getPeriodDays(props.periodType, props.referenceDate, props.rangeStart, props.rangeEnd)
)

const holidays = ref(new Map())

watch(
  [rawDays, () => props.holidayCountry],
  ([list, country]) => {
    getHolidays(list.map((date) => date.getFullYear()), country).then((map) => {
      holidays.value = map
    })
  },
  { immediate: true }
)

const days = computed(() => {
  const dayFormatter = new Intl.DateTimeFormat(props.locale, { weekday: 'short' })
  return rawDays.value.map((date) => {
    const key = toISODate(date)
    const weekend = isWeekend(date)
    const holidayNames = holidays.value.get(key)
    return {
      date: key,
      dayName: capitalize(dayFormatter.format(date)),
      dayNum: String(date.getDate()).padStart(2, '0'),
      highlighted: weekend || !!holidayNames,
      holidayName: holidayNames ? holidayNames.join(', ') : undefined,
    }
  })
})

function getRowTotal(row) {
  return days.value.reduce((acc, day) => acc + parseFloat(row.logs[day.date]?.hours || 0), 0)
}

const rowData = computed(() =>
  props.rows.map((row) => ({ ...row, total: getRowTotal(row) }))
)

function openLog(row, date) {
  const cell = row.logs[date]
  emit('open-log', {
    issueKey: row.issueKey,
    summary: row.summary,
    date,
    worklogId: cell?.worklogId || '',
    timeSpent: cell?.hours || '',
    comment: cell?.comment || '',
  })
}

function openIssue(issueKey) {
  OpenIssueInBrowser(issueKey)
}

const context = computed(() => ({ openLog, openIssue }))

const columnDefs = computed(() => {
  const unit = props.unit
  return [
    {
      colId: 'issue',
      headerName: t('issue'),
      pinned: 'left',
      width: 320,
      minWidth: 180,
      resizable: true,
      sortable: true,
      sort: 'asc',
      comparator: (a, b) => a.localeCompare(b, undefined, { numeric: true, sensitivity: 'base' }),
      valueGetter: (params) => params.data.issueKey,
      cellRenderer: IssueCellRenderer,
    },
    {
      colId: 'logged',
      headerName: t('logged'),
      headerTooltip: `${t('remainingEstimate')} / ${t('logged')}`,
      pinned: 'left',
      width: 110,
      minWidth: 90,
      resizable: true,
      sortable: false,
      cellClass: 'text-center font-weight-bold',
      valueGetter: (params) => params.data.total,
      valueFormatter: (params) => {
        const logged = formatHoursInUnit(params.value, unit)
        const remainingSeconds = params.data.remainingEstimateSeconds
        if (!remainingSeconds) return logged
        const remaining = formatHoursInUnit(remainingSeconds / 3600, unit)
        return `${remaining} / ${logged}`
      },
    },
    ...days.value.map((day) => ({
      headerName: `${day.dayName} ${day.dayNum}`,
      headerTooltip: day.holidayName,
      field: day.date,
      width: 96,
      minWidth: 84,
      resizable: true,
      sortable: false,
      cellClass: day.highlighted ? 'text-center day-off day-cell' : 'text-center day-cell',
      headerClass: day.highlighted ? 'day-off day-header' : 'day-header',
      tooltipValueGetter: () => day.holidayName,
      valueGetter: (params) => params.data.logs[day.date]?.hours,
      cellRenderer: DayCellRenderer,
    })),
  ]
})

const agTheme = computed(() =>
  props.theme === 'dark' ? themeQuartz.withPart(colorSchemeDark) : themeQuartz
)

function getContainerWidth() {
  const cardEl = cardRef.value?.$el ?? cardRef.value
  if (!cardEl) return 0
  const wrapperEl = cardEl.querySelector('.ag-root-wrapper')
  return Math.floor(wrapperEl?.clientWidth || cardEl.clientWidth || 0)
}

function fitIssueColumnToGrid(force = false) {
  const api = gridApi.value
  if (!api || isApplyingFit) return

  const allCols = api.getAllGridColumns() || []
  const issueCol = allCols.find((col) => col.getColId() === 'issue')
  if (!issueCol) return

  const containerWidth = getContainerWidth()
  if (!containerWidth) return

  const otherColsWidth = allCols
    .filter((col) => col.getColId() !== 'issue')
    .reduce((sum, col) => sum + col.getActualWidth(), 0)

  const minIssueWidth = issueCol.getColDef().minWidth ?? 180
  const availableForIssue = containerWidth - otherColsWidth - 2
  const targetWidth = Math.max(minIssueWidth, availableForIssue)
  const currentWidth = issueCol.getActualWidth()

  // If the user manually resized 'issue' narrower than what's needed to fill
  // the grid, keep their narrower width unless force=true or the grid grew
  // and they didn't explicitly shrink it below targetWidth.
  if (!force && userResizedIssue.value && targetWidth > currentWidth) {
    return
  }

  if (Math.abs(targetWidth - currentWidth) > 2) {
    isApplyingFit = true
    try {
      api.setColumnWidths([{ key: issueCol, newWidth: targetWidth }], true)
    } finally {
      queueMicrotask(() => {
        isApplyingFit = false
      })
    }
  }
}

function handleContainerResize() {
  const currentWidth = getContainerWidth()
  const grew = currentWidth > lastCardWidth + 2
  lastCardWidth = currentWidth

  if (grew) {
    // When the window/card grows (e.g. maximize), allow issue column to expand
    // to fill the extra space while still letting the user shrink it afterward.
    userResizedIssue.value = false
    fitIssueColumnToGrid(true)
  } else if (!userResizedIssue.value) {
    fitIssueColumnToGrid(false)
  }
}

function scheduleContainerResize() {
  if (rafId !== null) cancelAnimationFrame(rafId)
  rafId = requestAnimationFrame(() => {
    rafId = null
    handleContainerResize()
  })
}

function onGridReady(params) {
  gridApi.value = params.api
  nextTick(() => {
    lastCardWidth = getContainerWidth()
    fitIssueColumnToGrid(true)
  })
}

function onGridSizeChanged() {
  scheduleContainerResize()
}

function onColumnResized(params) {
  if (isApplyingFit) return
  if (params.source && params.source !== 'api') {
    const affectsIssue = params.columns?.some((c) => c.getColId() === 'issue')
    if (affectsIssue) {
      userResizedIssue.value = true
    } else if (!userResizedIssue.value) {
      fitIssueColumnToGrid(false)
    }
  }
}

function handleResizeHandleDown(event) {
  const target = event.target
  if (target instanceof Element && target.closest('.ag-header-cell-resize')) {
    userResizedIssue.value = true
  }
}

watch(
  days,
  async () => {
    userResizedIssue.value = false
    await nextTick()
    lastCardWidth = getContainerWidth()
    fitIssueColumnToGrid(true)
  },
  { flush: 'post' }
)

onMounted(() => {
  const cardEl = cardRef.value?.$el ?? cardRef.value
  cardElForListeners = cardEl || null
  lastCardWidth = getContainerWidth()
  if (cardEl) {
    cardEl.addEventListener('pointerdown', handleResizeHandleDown, true)
    cardEl.addEventListener('mousedown', handleResizeHandleDown, true)
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(() => {
        scheduleContainerResize()
      })
      resizeObserver.observe(cardEl)
    }
  }
})

onBeforeUnmount(() => {
  if (rafId !== null) cancelAnimationFrame(rafId)
  if (cardElForListeners) {
    cardElForListeners.removeEventListener('pointerdown', handleResizeHandleDown, true)
    cardElForListeners.removeEventListener('mousedown', handleResizeHandleDown, true)
    cardElForListeners = null
  }
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<style scoped>
.grid-card {
  width: 100%;
  max-width: 100%;
  min-width: 0;
  overflow: hidden;
  --wails-draggable: no-drag;
}

.ag-theme-timesheet {
  width: 100%;
  pointer-events: auto;
}

.ag-theme-timesheet :deep(.day-off) {
  color: rgb(var(--v-theme-error));
  background-color: rgba(var(--v-theme-error), 0.08);
}

.ag-theme-timesheet :deep(.day-header .ag-header-cell-comp-wrapper),
.ag-theme-timesheet :deep(.day-header .ag-header-cell-label) {
  justify-content: center;
  overflow: visible;
}

.ag-theme-timesheet :deep(.day-header .ag-header-cell-text) {
  overflow: visible;
  text-overflow: clip;
  white-space: nowrap;
}

.ag-theme-timesheet :deep(.day-cell) {
  display: flex;
  align-items: center;
  justify-content: center;
  padding-left: 4px;
  padding-right: 4px;
  overflow: visible;
  text-overflow: clip;
  white-space: nowrap;
}
</style>
