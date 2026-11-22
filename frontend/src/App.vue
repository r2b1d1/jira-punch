<script setup>
import { ref, computed, watch } from 'vue'
import { useTheme } from 'vuetify'
import AppToolbar from './components/AppToolbar.vue'
import LoginPage from './components/LoginPage.vue'
import LogWorkDialog from './components/LogWorkDialog.vue'
import TimesheetGrid from './components/TimesheetGrid.vue'
import TimesheetToolbar from './components/TimesheetToolbar.vue'
import { getPeriodDays, toISODate } from './utils/period'
import { loadPreference, savePreference } from './utils/storage'
import { ExportTimesheetExcel, FetchTimesheet, Logout } from '../wailsjs/go/main/App'

const PREFERENCE_KEYS = {
  locale: 'jira-punch.locale',
  theme: 'jira-punch.theme',
  holidayCountry: 'jira-punch.holidayCountry',
  totalUnit: 'jira-punch.totalUnit',
}

const vuetifyTheme = useTheme()
vuetifyTheme.change(
  loadPreference(
    PREFERENCE_KEYS.theme,
    window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  )
)

const theme = computed({
  get: () => vuetifyTheme.global.name.value,
  set: (value) => { vuetifyTheme.change(value) },
})

watch(theme, (value) => savePreference(PREFERENCE_KEYS.theme, value))

const locale = ref(
  loadPreference(PREFERENCE_KEYS.locale, navigator.language?.toLowerCase().startsWith('fr') ? 'fr' : 'en')
)

watch(locale, (value) => savePreference(PREFERENCE_KEYS.locale, value))

const holidayCountry = ref(loadPreference(PREFERENCE_KEYS.holidayCountry, 'FR'))

watch(holidayCountry, (value) => savePreference(PREFERENCE_KEYS.holidayCountry, value))

const isAuthenticated = ref(false)
const currentUser = ref(null)

function onAuthenticated(user) {
  currentUser.value = user
  isAuthenticated.value = true
}

async function onLogout() {
  await Logout()
  currentUser.value = null
  isAuthenticated.value = false
}

const periodType = ref('week')
const referenceDate = ref(new Date())
const rangeStart = ref(null)
const rangeEnd = ref(null)
const includeClosed = ref(false)
const totalUnit = ref(loadPreference(PREFERENCE_KEYS.totalUnit, 'hours'))

watch(totalUnit, (value) => savePreference(PREFERENCE_KEYS.totalUnit, value))

const rows = ref([])
const loadingRows = ref(false)
const rowsError = ref('')

async function reloadTimesheet() {
  if (!isAuthenticated.value) {
    rows.value = []
    return
  }

  const days = getPeriodDays(periodType.value, referenceDate.value, rangeStart.value, rangeEnd.value)
  if (days.length === 0) return

  loadingRows.value = true
  rowsError.value = ''
  try {
    rows.value = await FetchTimesheet(toISODate(days[0]), toISODate(days[days.length - 1]), includeClosed.value)
  } catch (err) {
    rowsError.value = String(err)
    rows.value = []
  } finally {
    loadingRows.value = false
  }
}

watch([periodType, referenceDate, rangeStart, rangeEnd, includeClosed, isAuthenticated], reloadTimesheet, { immediate: true })

const exporting = ref(false)

async function onExport() {
  if (exporting.value) return

  const days = getPeriodDays(periodType.value, referenceDate.value, rangeStart.value, rangeEnd.value)
  if (days.length === 0) return

  exporting.value = true
  rowsError.value = ''
  try {
    await ExportTimesheetExcel(rows.value, toISODate(days[0]), toISODate(days[days.length - 1]))
  } catch (err) {
    rowsError.value = String(err)
  } finally {
    exporting.value = false
  }
}

const logDialogOpen = ref(false)
const logDialogIssueKey = ref('')
const logDialogSummary = ref('')
const logDialogDate = ref('')
const logDialogWorklogId = ref('')
const logDialogTimeSpent = ref('')
const logDialogComment = ref('')

function onOpenLog({ issueKey, summary, date, worklogId, timeSpent, comment }) {
  logDialogIssueKey.value = issueKey
  logDialogSummary.value = summary
  logDialogDate.value = date
  logDialogWorklogId.value = worklogId || ''
  logDialogTimeSpent.value = timeSpent || ''
  logDialogComment.value = comment || ''
  logDialogOpen.value = true
}

const periodTotalHours = computed(() => {
  const dateKeys = new Set(
    getPeriodDays(periodType.value, referenceDate.value, rangeStart.value, rangeEnd.value).map(toISODate)
  )
  let total = 0
  for (const row of rows.value) {
    for (const [date, cell] of Object.entries(row.logs)) {
      if (dateKeys.has(date)) total += parseFloat(cell.hours || 0)
    }
  }
  return total
})
</script>

<template>
  <v-app>
    <AppToolbar
      v-model:locale="locale"
      v-model:theme="theme"
      v-model:holiday-country="holidayCountry"
      :authenticated="isAuthenticated"
      :user-display-name="currentUser?.displayName"
      @logout="onLogout"
    />
    <v-main>
      <LoginPage v-if="!isAuthenticated" :locale="locale" @authenticated="onAuthenticated" />
      <template v-else>
        <TimesheetToolbar
          v-model:period-type="periodType"
          v-model:reference-date="referenceDate"
          v-model:range-start="rangeStart"
          v-model:range-end="rangeEnd"
          v-model:include-closed="includeClosed"
          v-model:unit="totalUnit"
          :locale="locale"
          :total-hours="periodTotalHours"
          :exporting="exporting"
          @export="onExport"
        />
        <v-progress-linear v-if="loadingRows" indeterminate color="primary" />
        <v-alert v-if="rowsError" type="error" variant="tonal" density="compact" class="ma-2">
          {{ rowsError }}
        </v-alert>
        <TimesheetGrid
          :period-type="periodType"
          :reference-date="referenceDate"
          :range-start="rangeStart"
          :range-end="rangeEnd"
          :locale="locale"
          :theme="theme"
          :rows="rows"
          :unit="totalUnit"
          :holiday-country="holidayCountry"
          @open-log="onOpenLog"
        />
        <LogWorkDialog
          v-model="logDialogOpen"
          :issue-key="logDialogIssueKey"
          :summary="logDialogSummary"
          :date="logDialogDate"
          :worklog-id="logDialogWorklogId"
          :initial-time-spent="logDialogTimeSpent"
          :initial-comment="logDialogComment"
          :locale="locale"
          @logged="reloadTimesheet"
        />
      </template>
    </v-main>
  </v-app>
</template>
