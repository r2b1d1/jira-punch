<template>
  <v-card flat border>
    <div class="table-scroll">
      <v-table hover density="comfortable">
        <thead>
          <tr>
            <th class="text-left issue-col sortable" :style="{ width: issueColWidth + 'px' }" @click="toggleSort">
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
            <th class="text-center font-weight-bold total-col" :style="{ left: issueColWidth + 'px' }">{{ t('logged') }}</th>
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
            <td class="issue-col" :style="{ width: issueColWidth + 'px' }">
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
            <td class="text-center font-weight-bold total-col" :style="{ left: issueColWidth + 'px' }">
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
import { computed, ref, watch } from 'vue'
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
  /* auto still means "fill available width" for a block-level table;
     fit-content actually shrink-wraps to the declared column widths. */
  width: fit-content;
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
  right: 0;
  bottom: 0;
  width: 6px;
  cursor: col-resize;
  touch-action: none;
}
.col-resize-handle:hover,
:global(body.col-resizing) .col-resize-handle {
  background-color: rgb(var(--v-theme-primary));
  opacity: 0.4;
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
thead .issue-col,
thead .total-col {
  z-index: 2;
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
