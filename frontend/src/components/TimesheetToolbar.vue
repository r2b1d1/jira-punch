<template>
  <v-toolbar flat density="comfortable" class="timesheet-toolbar px-2">
    <v-menu location="bottom start">
      <template #activator="{ props: menuProps }">
        <v-btn
          v-bind="menuProps"
          variant="outlined"
          append-icon="mdi-menu-down"
          density="comfortable"
        >
          {{ t(periodType) }}
        </v-btn>
      </template>
      <v-list density="compact">
        <v-list-item
          v-for="option in periodOptions"
          :key="option"
          :active="option === periodType"
          color="primary"
          @click="emit('update:periodType', option)"
        >
          <v-list-item-title>{{ t(option) }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-menu>

    <template v-if="periodType !== 'custom'">
      <v-btn icon="mdi-chevron-left" variant="text" class="ml-2" @click="shift(-1)" />
      <v-btn variant="text" class="period-label text-none" @click="goToday">{{ periodLabel }}</v-btn>
      <v-btn icon="mdi-chevron-right" variant="text" @click="shift(1)" />
    </template>
    <template v-else>
      <v-text-field
        :model-value="rangeStart"
        type="date"
        density="compact"
        hide-details
        variant="outlined"
        style="max-width: 160px"
        class="ml-3"
        @update:model-value="(v) => emit('update:rangeStart', v)"
      />
      <span class="mx-2">–</span>
      <v-text-field
        :model-value="rangeEnd"
        type="date"
        density="compact"
        hide-details
        variant="outlined"
        style="max-width: 160px"
        @update:model-value="(v) => emit('update:rangeEnd', v)"
      />
    </template>

    <v-checkbox
      :model-value="includeClosed"
      density="comfortable"
      hide-details
      :label="t('includeClosed')"
      class="ml-4 flex-grow-0"
      @update:model-value="(v) => emit('update:includeClosed', v)"
    />

    <v-spacer />

    <v-tooltip :text="t('exportExcel')" location="bottom">
      <template #activator="{ props: tooltipProps }">
        <v-btn
          v-bind="tooltipProps"
          icon="mdi-microsoft-excel"
          variant="text"
          class="ml-2"
          :loading="exporting"
          @click="emit('export')"
        />
      </template>
    </v-tooltip>

    <div class="d-flex align-center total-display">
      <span class="text-body-2 text-grey mr-2">{{ t('total') }}:</span>
      <span class="font-weight-bold mr-2">{{ formattedTotal }}</span>
      <v-btn-toggle
        :model-value="unit"
        mandatory
        density="comfortable"
        variant="outlined"
        divided
        @update:model-value="(v) => emit('update:unit', v)"
      >
        <v-btn value="hours">{{ t('hours') }}</v-btn>
        <v-btn value="days">{{ t('days') }}</v-btn>
      </v-btn-toggle>
    </div>
  </v-toolbar>
</template>

<script setup>
import { computed } from 'vue'
import { getWeekRange, getMonthRange, shiftReferenceDate, formatPeriodLabel } from '../utils/period'
import { translate } from '../i18n/labels'
import { HOURS_PER_DAY } from '../utils/units'

const props = defineProps({
  periodType: { type: String, default: 'week' },
  referenceDate: { type: [String, Date], default: () => new Date() },
  rangeStart: { type: [String, Date], default: null },
  rangeEnd: { type: [String, Date], default: null },
  locale: { type: String, default: 'en' },
  totalHours: { type: Number, default: 0 },
  includeClosed: { type: Boolean, default: false },
  exporting: { type: Boolean, default: false },
  unit: { type: String, default: 'hours' },
})

const emit = defineEmits([
  'update:periodType',
  'update:referenceDate',
  'update:rangeStart',
  'update:rangeEnd',
  'update:includeClosed',
  'update:unit',
  'export',
])

const periodOptions = ['week', 'month', 'custom']

function t(key) {
  return translate(props.locale, key)
}

const formattedTotal = computed(() => {
  if (props.unit === 'days') {
    return `${(props.totalHours / HOURS_PER_DAY).toFixed(1)} ${t('days').toLowerCase()}`
  }
  return `${props.totalHours.toFixed(1)}h`
})

const periodLabel = computed(() => {
  const { start, end } = props.periodType === 'month'
    ? getMonthRange(props.referenceDate)
    : getWeekRange(props.referenceDate)
  return formatPeriodLabel(props.periodType, start, end, props.locale)
})

function shift(direction) {
  emit('update:referenceDate', shiftReferenceDate(props.referenceDate, props.periodType, direction))
}

function goToday() {
  emit('update:referenceDate', new Date())
}
</script>

<style scoped>
.timesheet-toolbar :deep(.v-toolbar__content) {
  flex-wrap: wrap;
  gap: 8px;
}
.period-label {
  min-width: 160px;
  font-weight: 600;
}
</style>
