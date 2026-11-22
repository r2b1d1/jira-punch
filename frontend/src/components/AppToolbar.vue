<template>
  <v-app-bar flat density="comfortable">
    <v-img src="/logo.png" max-width="32" max-height="32" class="ml-3 mr-2" contain />
    <v-toolbar-title>{{ userDisplayName || 'Jira Punch' }}</v-toolbar-title>
    <v-spacer />

    <v-menu location="bottom end">
      <template #activator="{ props: menuProps }">
        <v-btn v-bind="menuProps" icon="mdi-dots-vertical" />
      </template>
      <v-list density="compact" min-width="220">
        <v-list-subheader>{{ t('language') }}</v-list-subheader>
        <v-list-item
          v-for="option in localeOptions"
          :key="option"
          :active="option === locale"
          color="primary"
          @click="emit('update:locale', option)"
        >
          <v-list-item-title>{{ localeLabels[option] }}</v-list-item-title>
        </v-list-item>

        <v-divider class="my-1" />

        <v-list-subheader>{{ t('holidayCountry') }}</v-list-subheader>
        <v-list-item @click.stop>
          <v-autocomplete
            :model-value="holidayCountry"
            :items="countryOptions"
            item-title="name"
            item-value="code"
            density="compact"
            variant="outlined"
            hide-details
            clearable
            :placeholder="t('noHolidays')"
            @click.stop
            @update:model-value="(v) => emit('update:holidayCountry', v || '')"
          />
        </v-list-item>

        <v-divider class="my-1" />

        <v-list-subheader>{{ t('theme') }}</v-list-subheader>
        <v-list-item
          v-for="option in themeOptions"
          :key="option"
          :active="option === theme"
          color="primary"
          :prepend-icon="option === 'dark' ? 'mdi-weather-night' : 'mdi-white-balance-sunny'"
          @click="emit('update:theme', option)"
        >
          <v-list-item-title>{{ t(option) }}</v-list-item-title>
        </v-list-item>

        <template v-if="authenticated">
          <v-divider class="my-1" />
          <v-list-item prepend-icon="mdi-logout" @click="emit('logout')">
            <v-list-item-title>{{ t('signOut') }}</v-list-item-title>
          </v-list-item>
        </template>
      </v-list>
    </v-menu>
  </v-app-bar>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { translate } from '../i18n/labels'
import { getAvailableCountries } from '../utils/holidays'

const props = defineProps({
  locale: { type: String, default: 'en' },
  theme: { type: String, default: 'light' },
  holidayCountry: { type: String, default: '' },
  authenticated: { type: Boolean, default: false },
  userDisplayName: { type: String, default: '' },
})

const emit = defineEmits(['update:locale', 'update:theme', 'update:holidayCountry', 'logout'])

const localeOptions = ['en', 'fr']
const themeOptions = ['light', 'dark']
const localeLabels = { en: 'English', fr: 'Français' }
const countryOptions = ref([])

onMounted(async () => {
  countryOptions.value = await getAvailableCountries()
})

function t(key) {
  return translate(props.locale, key)
}
</script>
