<template>
  <v-container class="fill-height" fluid>
    <v-row justify="center" align="center" class="fill-height">
      <v-col cols="12" sm="8" md="5" lg="4">
        <v-card flat :loading="loading">
          <v-card-title class="text-h6">{{ t('loginTitle') }}</v-card-title>
          <v-card-text>
            <v-form @submit.prevent="submit">
              <v-text-field
                v-model="domain"
                :label="t('domain')"
                placeholder="yourcompany.atlassian.net"
                variant="outlined"
                density="comfortable"
                class="mb-2"
                :disabled="loading"
              />
              <v-text-field
                v-model="token"
                :label="t('token')"
                :type="showToken ? 'text' : 'password'"
                :append-inner-icon="showToken ? 'mdi-eye-off' : 'mdi-eye'"
                variant="outlined"
                density="comfortable"
                class="mb-2"
                :disabled="loading"
                @click:append-inner="showToken = !showToken"
              />

              <v-alert v-if="error" type="error" density="compact" variant="tonal" class="mb-4">
                {{ error }}
              </v-alert>

              <v-btn type="submit" color="primary" block :loading="loading" :disabled="!canSubmit">
                {{ t('signIn') }}
              </v-btn>
            </v-form>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </v-container>
</template>

<script setup>
import { ref, computed } from 'vue'
import { translate } from '../i18n/labels'
import { VerifyJiraCredentials } from '../../wailsjs/go/main/App'

const props = defineProps({
  locale: { type: String, default: 'en' },
})

const emit = defineEmits(['authenticated'])

const domain = ref('')
const token = ref('')
const showToken = ref(false)
const loading = ref(false)
const error = ref('')

const canSubmit = computed(() => !!(domain.value.trim() && token.value.trim()))

function t(key) {
  return translate(props.locale, key)
}

async function submit() {
  if (!canSubmit.value || loading.value) return
  loading.value = true
  error.value = ''
  try {
    const user = await VerifyJiraCredentials(domain.value.trim(), token.value.trim())
    emit('authenticated', user)
  } catch (err) {
    error.value = String(err)
  } finally {
    loading.value = false
  }
}
</script>
