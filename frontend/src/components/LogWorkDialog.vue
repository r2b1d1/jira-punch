<template>
  <v-dialog :model-value="modelValue" max-width="480" persistent @update:model-value="onDialogUpdate">
    <v-card>
      <v-card-title class="text-h6 mt-2">{{ worklogId ? t('editWork') : t('logWork') }}</v-card-title>
      <v-card-text>
        <div class="mb-4">
          <v-chip size="small" color="blue" label>{{ issueKey }}</v-chip>
          <div class="text-body-2 mt-3">{{ summary }}</div>
        </div>

        <v-progress-linear v-if="loadingDetails" indeterminate color="primary" class="mb-4" />

        <v-form @submit.prevent="submit">
          <v-text-field
            v-model="date"
            type="date"
            :label="t('date')"
            variant="outlined"
            density="comfortable"
            class="mb-2 no-date-icon"
            :disabled="saving"
          />
          <v-text-field
            v-model="timeSpent"
            :label="t('workedTime')"
            placeholder="e.g. 2h 30m"
            variant="outlined"
            density="comfortable"
            class="mb-2"
            :disabled="saving"
          />
          <v-textarea
            v-model="comment"
            :label="t('description')"
            variant="outlined"
            density="comfortable"
            rows="3"
            class="mb-2"
            :disabled="saving"
          />
          <v-text-field
            :model-value="originalEstimate"
            :label="t('originalEstimate')"
            variant="outlined"
            density="comfortable"
            class="mb-2"
            readonly
          />
          <v-text-field
            :model-value="remainingEstimate"
            :label="t('remainingEstimate')"
            variant="outlined"
            density="comfortable"
            readonly
          />

          <v-alert v-if="error" type="error" density="compact" variant="tonal" class="mt-2">
            {{ error }}
          </v-alert>
        </v-form>
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" :disabled="saving" @click="close">{{ t('cancel') }}</v-btn>
        <v-btn color="primary" :loading="saving" :disabled="!timeSpent.trim()" @click="submit">
          {{ t('save') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup>
import { ref, watch } from 'vue'
import { translate } from '../i18n/labels'
import { GetIssueDetails, LogWork } from '../../wailsjs/go/main/App'

const props = defineProps({
  modelValue: { type: Boolean, default: false },
  issueKey: { type: String, default: '' },
  summary: { type: String, default: '' },
  date: { type: String, default: '' },
  worklogId: { type: String, default: '' },
  initialTimeSpent: { type: String, default: '' },
  initialComment: { type: String, default: '' },
  locale: { type: String, default: 'en' },
})

const emit = defineEmits(['update:modelValue', 'logged'])

const date = ref(props.date)
const worklogId = ref('')
const timeSpent = ref('')
const comment = ref('')
const originalEstimate = ref('')
const remainingEstimate = ref('')
const loadingDetails = ref(false)
const saving = ref(false)
const error = ref('')

function t(key) {
  return translate(props.locale, key)
}

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) return

    date.value = props.date
    worklogId.value = props.worklogId
    timeSpent.value = props.initialTimeSpent
    comment.value = props.initialComment
    originalEstimate.value = ''
    remainingEstimate.value = ''
    error.value = ''

    loadingDetails.value = true
    try {
      const details = await GetIssueDetails(props.issueKey)
      originalEstimate.value = details.originalEstimate || ''
      remainingEstimate.value = details.remainingEstimate || ''
    } catch (err) {
      error.value = String(err)
    } finally {
      loadingDetails.value = false
    }
  }
)

function onDialogUpdate(value) {
  if (!value) close()
}

function close() {
  if (saving.value) return
  emit('update:modelValue', false)
}

async function submit() {
  if (!timeSpent.value.trim() || saving.value) return
  saving.value = true
  error.value = ''
  try {
    await LogWork({
      issueKey: props.issueKey,
      worklogId: worklogId.value,
      date: date.value,
      timeSpent: timeSpent.value.trim(),
      comment: comment.value.trim(),
    })
    emit('logged')
    emit('update:modelValue', false)
  } catch (err) {
    error.value = String(err)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.no-date-icon :deep(input[type='date']::-webkit-calendar-picker-indicator) {
  display: none;
}
</style>
