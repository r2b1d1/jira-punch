<template>
  <v-card flat border>
    <div class="table-scroll" :style="{ '--min-table-width': minTableWidth + 'px' }">
      <v-table hover density="comfortable">
        <thead>
          <tr>
            <th
              ref="issueColHeaderEl"
              class="text-left issue-col sortable"
              @click="toggleSort"
            >
              <div class="d-flex align-center">
                {{ t('issue') }}
                <v-icon size="small" class="ml-1">{{ sortDirection === 'asc' ? 'mdi-arrow-up' : 'mdi-arrow-down' }}</v-icon>
              </div>
              <div
                class="col-resize-handle"
                @mousedown.stop="startResize"
                @click.stop
              ></div>
            </th>
            <th class="text-center font-weight-bold total-col" :style="{ left: actualIssueColWidth + 'px' }">{{ t('logged') }}</th>
            <th
              v-for="day in days"
              :key="day.date"
              class="text-center pa-1 day-col"
              :class="{ 'day-off': day.highlighted }"
              :title="day.holidayName"
            >
              <div class="text-caption text-grey">{{ day.dayName }}</div>
              <div class="font-weight-bold">{{ day.dayNum }}</div>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in sortedRows" :key="row.issueKey">
            <!-- Colonne Issue Jira -->
            <td class="issue-col">
              <div class="d-flex align-center">
                <v-chip
                  size="x-small"
                  :color="row.resolved ? 'green' : 'blue'"
                  class="mr-2"
                  label
                  link
                  @click="openIssue(row.issueKey)"
                >{{ row.issueKey }}</v-chip>
                <span class="summary-text text-truncate" :title="row.summary">{{ row.summary }}</span>
              </div>
            </td>

            <!-- Total de la ligne -->
            <td class="text-center font-weight-bold total-col" :style="{ left: actualIssueColWidth + 'px' }">
              {{ getRowTotal(row) }}h
            </td>

            <!-- Colonnes d'heures journalières -->
            <td
              v-for="day in days"
              :key="day.date"
              class="text-center pa-1 day-col"
              :class="{ 'day-off': day.highlighted }"
              :title="day.holidayName"
            >
              <v-btn
                variant="text"
                block
                density="compact"
                :color="row.logs[day.date]?.hours ? 'primary' : 'default'"
                :class="{ 'font-weight-bold': row.logs[day.date]?.hours }"
                @click="openLog(row, day.date)"
              >
                {{ row.logs[day.date]?.hours || '-' }}
              </v-btn>
            </td>
          </tr>
        </tbody>
      </v-table>
    </div>
  </v-card>
</template>

<script setup>
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { getPeriodDays, isWeekend, toISODate } from '../utils/period'
import { translate } from '../i18n/labels'
import { getHolidays } from '../utils/holidays'
import { OpenIssueInBrowser } from '../../wailsjs/go/main/App'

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
  rows: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['open-log'])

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
  rawDays,
  (list) => {
    getHolidays(list.map((date) => date.getFullYear())).then((map) => {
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

const sortDirection = ref('asc')

function toggleSort() {
  sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
}

const sortedRows = computed(() => {
  const sorted = [...props.rows].sort((a, b) =>
    a.issueKey.localeCompare(b.issueKey, undefined, { numeric: true, sensitivity: 'base' })
  )
  if (sortDirection.value === 'desc') sorted.reverse()
  return sorted
})

function openIssue(issueKey) {
  OpenIssueInBrowser(issueKey)
}

const ISSUE_COL_MIN = 220
const ISSUE_COL_MAX = 640
const ISSUE_COL_STORAGE_KEY = 'jira-punch.issueColWidth'
// Must match the .total-col / .day-col widths in the <style> block below.
const TOTAL_COL_WIDTH = 90
const DAY_COL_WIDTH = 52

function loadIssueColWidth() {
  try {
    const stored = Number(localStorage.getItem(ISSUE_COL_STORAGE_KEY))
    if (stored >= ISSUE_COL_MIN && stored <= ISSUE_COL_MAX) return stored
  } catch {
    // localStorage unavailable; fall back to the default.
  }
  return 380
}

const issueColWidth = ref(loadIssueColWidth())

// The table is never allowed to shrink below this (horizontal scroll kicks
// in instead), which is what keeps issueColWidth acting as a true minimum -
// table-layout:fixed does not reliably honor a plain min-width on the cell
// itself once the table has to shrink to fit its container.
const minTableWidth = computed(
  () => issueColWidth.value + TOTAL_COL_WIDTH + days.value.length * DAY_COL_WIDTH
)

// issueColWidth is the user's resizable *minimum*; the column can grow wider
// than that to fill leftover table width (see the table-layout CSS below).
// The "Logged" column is sticky right after it, so its offset has to track
// the issue column's actual rendered width, not just the stored minimum.
const issueColHeaderEl = ref(null)
const actualIssueColWidth = ref(issueColWidth.value)
let issueColResizeObserver = null

onMounted(() => {
  if (!issueColHeaderEl.value || typeof ResizeObserver === 'undefined') return
  issueColResizeObserver = new ResizeObserver(([entry]) => {
    // contentRect excludes padding/border; the sticky offset needs the full
    // border-box width (what getBoundingClientRect/offsetWidth report).
    actualIssueColWidth.value = entry.target.offsetWidth
  })
  issueColResizeObserver.observe(issueColHeaderEl.value)
})

onBeforeUnmount(() => {
  issueColResizeObserver?.disconnect()
})

function startResize(event) {
  const startX = event.clientX
  const startWidth = issueColWidth.value
  document.body.classList.add('col-resizing')

  function onMouseMove(moveEvent) {
    const next = startWidth + (moveEvent.clientX - startX)
    issueColWidth.value = Math.min(ISSUE_COL_MAX, Math.max(ISSUE_COL_MIN, next))
  }

  function onMouseUp() {
    document.body.classList.remove('col-resizing')
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
    try {
      localStorage.setItem(ISSUE_COL_STORAGE_KEY, String(issueColWidth.value))
    } catch {
      // localStorage unavailable; resize still works for this session.
    }
  }

  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}
</script>

<style scoped>
.table-scroll {
  overflow-x: auto;
}
.table-scroll :deep(table) {
  /* Fixed layout + every column except .issue-col having an explicit
     width means the issue column is the only "flexible" one: it
     absorbs all leftover width instead of leaving blank space, while
     day/total columns stay exactly their declared size. min-width
     (set from JS, see minTableWidth) stops the table - and so the
     issue column - shrinking below issueColWidth; past that point it
     scrolls horizontally instead. */
  width: 100%;
  min-width: var(--min-table-width);
  table-layout: fixed;
}
.issue-col {
  position: sticky;
  left: 0;
  z-index: 1;
  background-color: rgb(var(--v-theme-surface));
}
.summary-text {
  flex: 1 1 auto;
  min-width: 0;
}
.sortable {
  cursor: pointer;
  user-select: none;
}
.col-resize-handle {
  position: absolute;
  top: 0;
  right: -6px;
  bottom: 0;
  width: 12px;
  cursor: col-resize;
  touch-action: none;
  z-index: 4;
}
.col-resize-handle::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 50%;
  width: 2px;
  transform: translateX(-50%);
  background-color: rgba(var(--v-theme-on-surface), 0.2);
}
.col-resize-handle:hover::after,
:global(body.col-resizing) .col-resize-handle::after {
  background-color: rgb(var(--v-theme-primary));
  width: 3px;
}
:global(body.col-resizing) {
  cursor: col-resize;
  user-select: none;
}
.total-col {
  width: 90px;
  position: sticky;
  z-index: 1;
  background-color: rgb(var(--v-theme-surface));
}
thead .total-col {
  z-index: 2;
}
/* Higher than thead .total-col: the resize handle overlaps a few px into
   the total column, and position:sticky gives each th its own stacking
   context, so the handle's own z-index can't out-rank that sibling th -
   only raising the issue header itself works. */
thead .issue-col {
  z-index: 3;
}
.total-col::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: 1px;
  box-shadow: 2px 0 4px rgba(0, 0, 0, 0.25);
}
.day-col {
  width: 52px;
  white-space: nowrap;
}
.day-off {
  background-color: rgba(var(--v-theme-error), 0.14);
}
th.day-off {
  color: rgb(var(--v-theme-error));
}
.day-off :deep(.v-btn) {
  color: rgb(var(--v-theme-error));
}
</style>
