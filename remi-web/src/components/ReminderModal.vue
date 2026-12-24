<script setup lang="ts">
import { computed, nextTick, reactive, ref, toRaw, watch } from 'vue'
import {
  NButton, NDatePicker, NForm, NFormItem, NInput, NModal, NRadioButton, NRadioGroup, NSwitch, NTag,
  NTimePicker, NTooltip, useDialog, useMessage,
} from 'naive-ui'
import {
  PhBellRinging, PhCalendarBlank, PhCheck, PhCoins, PhFlagCheckered, PhInfinity, PhPaperPlaneTilt, PhPlus,
  PhSparkle, PhTrash, PhX,
} from '@phosphor-icons/vue'
import { CHANNEL_ICON, KIND_ICON } from '../icons'
import KindIcon from './KindIcon.vue'
import { api } from '../api'
import { CHANNEL_LABEL, describeResult, isoDate, shortDate } from '../format'
import { kindOf, refresh, store } from '../store'
import type { Channel, Repeat, ReminderInput } from '../types'

const message = useMessage()
const dialog = useDialog()

const REPEATS: { value: Repeat; label: string }[] = [
  { value: 'none', label: 'Una vez' },
  { value: 'daily', label: 'Diario' },
  { value: 'weekly', label: 'Semanal' },
  { value: 'monthly', label: 'Mensual' },
  { value: 'yearly', label: 'Anual' },
]
const WEEKDAYS = [[1, 'L'], [2, 'M'], [3, 'X'], [4, 'J'], [5, 'V'], [6, 'S'], [0, 'D']] as const
const BEFORE = [[30, '30 días'], [7, '1 semana'], [3, '3 días'], [1, '1 día'], [0, 'El mismo día']] as const
// Quick "lasts for" picks, thought for treatments (the end date is inclusive).
const DURATIONS = [[7, '1 semana'], [14, '2 semanas'], [21, '3 semanas'], [30, '1 mes']] as const
const MAX_PREVIEW = 3
// Advance notices suggested per type when creating (context/02_Alcance_MVP).
const DEFAULT_BEFORE: Record<string, number[]> = { pago: [1, 0], cumpleanos: [7, 1, 0], aniversario: [7, 0] }

function blank(date: string | null): ReminderInput {
  return {
    kind: 'tarea', subject: '', amount: '', date: date ?? isoDate(new Date()), end_date: '',
    times: ['19:00'], repeat: 'weekly', weekdays: [], before: [0], channels: [], active: true,
  }
}

const form = reactive<ReminderInput>(blank(null))
const hasEnd = ref(false)
const saving = ref(false)
const preview = ref<string[]>([])
const tried = ref(false) // show field errors only after the first save attempt
const subjectInput = ref<InstanceType<typeof NInput> | null>(null)

const editingId = computed(() => store.editor.id)
const kind = computed(() => kindOf(form.kind))
const configured = computed(() => store.config?.configured ?? [])
const allowsBefore = computed(() => !!kind.value?.before && ['none', 'monthly', 'yearly'].includes(form.repeat))
const subjectError = computed(() =>
  tried.value && kind.value?.required && !form.subject.trim() ? `Falta: ${kind.value.subject.toLowerCase()}` : '',
)
const weekdayHint = computed(() => {
  if (form.weekdays.length) return ''
  const day = new Date(`${form.date}T12:00:00`).toLocaleDateString('es', { weekday: 'long' })
  return `Sin elegir, se repite cada ${day} (el día de inicio).`
})
const dateLabel = computed(() => {
  if (form.kind === 'cumpleanos') return 'Fecha de nacimiento'
  if (form.kind === 'aniversario') return 'Fecha del aniversario'
  return form.repeat === 'none' ? 'Fecha' : 'Empieza'
})

// UI channels: "every configured channel" is stored as [] so channels added
// later are picked up automatically.
const channels = ref<Channel[]>([])

watch(
  () => store.editor.show,
  (show) => {
    if (!show) return
    const existing = store.reminders.find((r) => r.id === store.editor.id)
    if (existing) {
      // toRaw: structuredClone throws on Vue's reactive proxies.
      const { id: _id, ...input } = structuredClone(toRaw(existing))
      Object.assign(form, input)
    } else {
      Object.assign(form, blank(store.editor.date))
      applyKindDefaults()
    }
    hasEnd.value = !!form.end_date
    tried.value = false
    channels.value = form.channels.length ? [...form.channels] : [...configured.value]
  },
)

function applyKindDefaults() {
  const k = kind.value
  if (!k) return
  form.repeat = k.repeat
  form.times = [k.time]
  form.before = DEFAULT_BEFORE[k.id] ?? [0]
  if (!k.amount) form.amount = ''
}

function pickKind(id: string) {
  form.kind = id
  if (editingId.value === null) applyKindDefaults()
  nextTick(() => subjectInput.value?.focus())
}

function addDays(iso: string, n: number): string {
  const d = new Date(`${iso}T12:00:00`)
  d.setDate(d.getDate() + n)
  return isoDate(d)
}
const endFor = (days: number) => addDays(form.date, days - 1)
function setEnd(on: boolean) {
  hasEnd.value = on
  if (on && !form.end_date) form.end_date = endFor(21)
}

function toggleIn(list: number[], value: number, on: boolean) {
  const i = list.indexOf(value)
  if (on && i < 0) list.push(value)
  if (!on && i >= 0) list.splice(i, 1)
}

function payload(): ReminderInput {
  const sameAsAll = channels.value.length === configured.value.length && configured.value.every((c) => channels.value.includes(c))
  return {
    ...form,
    end_date: hasEnd.value && form.repeat !== 'none' ? form.end_date : '',
    before: allowsBefore.value ? form.before : [0],
    weekdays: form.repeat === 'weekly' ? form.weekdays : [],
    channels: sameAsAll ? [] : channels.value,
  }
}

// Live preview from the server, so message templates exist in one place.
let previewTimer: number | undefined
watch(
  [form, hasEnd],
  () => {
    window.clearTimeout(previewTimer)
    previewTimer = window.setTimeout(async () => {
      if (!store.editor.show) return
      try {
        preview.value = await api.preview(payload())
      } catch {
        preview.value = []
      }
    }, 250)
  },
  { deep: true },
)

async function save() {
  tried.value = true
  if (subjectError.value) {
    subjectInput.value?.focus()
    return
  }
  saving.value = true
  try {
    if (editingId.value === null) await api.create(payload())
    else await api.update(editingId.value, payload())
    message.success('Guardado')
    store.editor.show = false
    await refresh()
  } catch (e) {
    message.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

function remove() {
  const id = editingId.value
  if (id === null) return
  dialog.warning({
    title: '¿Eliminar este recordatorio?',
    content: 'Dejará de avisarte y se borra su historial.',
    positiveText: 'Eliminar',
    negativeText: 'Cancelar',
    onPositiveClick: async () => {
      try {
        await api.remove(id)
        message.success('Eliminado')
        store.editor.show = false
        await refresh()
      } catch (e) {
        message.error((e as Error).message)
      }
    },
  })
}

async function sendNow() {
  if (editingId.value === null) return
  try {
    message.info(describeResult(await api.sendNow(editingId.value)))
  } catch (e) {
    message.error((e as Error).message)
  }
}

const isBeforeStart = (ts: number) => ts < new Date(`${form.date}T00:00:00`).getTime()

function toggleChannel(ch: Channel, on: boolean) {
  channels.value = on ? [...channels.value, ch] : channels.value.filter((c) => c !== ch)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) save()
}
</script>

<template>
  <n-modal
    v-model:show="store.editor.show"
    preset="card"
    :title="editingId === null ? 'Nuevo recordatorio' : 'Editar recordatorio'"
    :style="{ width: 'min(640px, calc(100vw - 2 * var(--space)))' }"
    :content-style="{ maxHeight: 'calc(100dvh - 320px)', overflowY: 'auto' }"
    :bordered="false"
    :segmented="{ footer: 'soft' }"
    @keydown="onKeydown"
  >
    <n-form label-placement="top" :show-feedback="false" class="form">
      <section class="section">
        <h3><PhSparkle weight="duotone" :size="18" /> Qué</h3>
        <div class="kinds" role="radiogroup" aria-label="Tipo">
          <button
            v-for="k in store.config?.kinds"
            :key="k.id"
            type="button"
            role="radio"
            class="kind"
            :class="{ on: form.kind === k.id }"
            :style="{ '--c': k.color }"
            :aria-checked="form.kind === k.id"
            @click="pickKind(k.id)"
          >
            <KindIcon :kind="k.id" :size="32" />
            <span>{{ k.label }}</span>
          </button>
        </div>
        <div class="row" :class="{ single: !kind?.amount }">
          <n-form-item
            :label="kind?.subject"
            :required="kind?.required"
            :validation-status="subjectError ? 'error' : undefined"
            :feedback="subjectError"
            :show-feedback="!!subjectError"
          >
            <n-input
              ref="subjectInput"
              v-model:value="form.subject"
              :placeholder="`ej. ${kind?.placeholder ?? ''}`"
              :maxlength="120"
              clearable
            >
              <template #prefix><component :is="KIND_ICON[form.kind] ?? KIND_ICON.otro" weight="duotone" :size="18" /></template>
            </n-input>
          </n-form-item>
          <n-form-item v-if="kind?.amount" label="Monto (opcional)">
            <n-input v-model:value="form.amount" placeholder="$450" :maxlength="30">
              <template #prefix><PhCoins weight="duotone" :size="18" /></template>
            </n-input>
          </n-form-item>
        </div>
      </section>

      <section class="section">
        <h3><PhCalendarBlank weight="duotone" :size="18" /> Cuándo</h3>
        <n-form-item label="¿Cada cuánto?">
          <n-radio-group v-model:value="form.repeat" class="segmented">
            <n-radio-button v-for="r in REPEATS" :key="r.value" :value="r.value">{{ r.label }}</n-radio-button>
          </n-radio-group>
        </n-form-item>

        <n-form-item v-if="form.repeat === 'weekly'" label="Días">
          <div class="stack">
            <div class="chips">
              <n-tag
                v-for="[d, l] in WEEKDAYS"
                :key="d"
                class="day"
                checkable
                round
                :checked="form.weekdays.includes(d)"
                @update:checked="(on: boolean) => toggleIn(form.weekdays, d, on)"
              >{{ l }}</n-tag>
            </div>
            <span v-if="weekdayHint" class="hint muted">{{ weekdayHint }}</span>
          </div>
        </n-form-item>

        <div class="row">
          <n-form-item :label="dateLabel">
            <n-date-picker
              v-model:formatted-value="form.date"
              value-format="yyyy-MM-dd"
              format="dd/MM/yyyy"
              type="date"
              :clearable="false"
              class="grow"
            />
          </n-form-item>
          <n-form-item label="¿A qué hora?">
            <div class="chips">
              <div v-for="(_, i) in form.times" :key="i" class="time">
                <n-time-picker v-model:formatted-value="form.times[i]" value-format="HH:mm" format="HH:mm" :clearable="false" />
                <n-button v-if="form.times.length > 1" quaternary circle size="small" aria-label="Quitar hora" @click="form.times.splice(i, 1)">
                  <template #icon><PhX /></template>
                </n-button>
              </div>
              <n-tooltip v-if="form.times.length < 12">
                <template #trigger>
                  <n-button dashed circle aria-label="Otra hora" @click="form.times.push(form.times.at(-1) ?? '09:00')">
                    <template #icon><PhPlus /></template>
                  </n-button>
                </template>
                Otra hora
              </n-tooltip>
            </div>
          </n-form-item>
        </div>
        <span v-if="form.kind === 'cumpleanos' || form.kind === 'aniversario'" class="hint muted">
          El año sirve para calcular cuántos cumple.
        </span>

        <n-form-item v-if="form.repeat !== 'none'" label="¿Hasta cuándo?">
          <div class="stack">
            <n-radio-group :value="hasEnd" @update:value="setEnd">
              <n-radio-button :value="false">
                <span class="with-icon"><PhInfinity weight="bold" :size="16" /> Siempre</span>
              </n-radio-button>
              <n-radio-button :value="true">
                <span class="with-icon"><PhFlagCheckered weight="duotone" :size="16" /> Hasta una fecha</span>
              </n-radio-button>
            </n-radio-group>
            <div v-if="hasEnd" class="chips">
              <n-date-picker
                v-model:formatted-value="form.end_date"
                value-format="yyyy-MM-dd"
                format="dd/MM/yyyy"
                type="date"
                placeholder="Último día"
                :clearable="false"
                :is-date-disabled="isBeforeStart"
              />
              <n-tag
                v-for="[n, l] in DURATIONS"
                :key="n"
                checkable
                round
                :checked="form.end_date === endFor(n)"
                @update:checked="form.end_date = endFor(n)"
              >{{ l }}</n-tag>
            </div>
            <span v-if="hasEnd && form.end_date" class="hint muted">
              Último aviso el {{ shortDate(form.end_date, true) }}; después se apaga solo.
            </span>
          </div>
        </n-form-item>
      </section>

      <section class="section">
        <h3><PhBellRinging weight="duotone" :size="18" /> Cómo te aviso</h3>
        <n-form-item v-if="allowsBefore" label="Avisarme">
          <div class="chips">
            <n-tag
              v-for="[d, l] in BEFORE"
              :key="d"
              checkable
              round
              :checked="form.before.includes(d)"
              @update:checked="(on: boolean) => toggleIn(form.before, d, on)"
            >{{ l }}</n-tag>
          </div>
        </n-form-item>

        <n-form-item label="Por">
          <div class="chips">
            <n-tooltip v-for="ch in store.config?.channels" :key="ch" :disabled="configured.includes(ch)">
              <template #trigger>
                <n-tag
                  checkable
                  round
                  :disabled="!configured.includes(ch)"
                  :checked="channels.includes(ch)"
                  @update:checked="(on: boolean) => toggleChannel(ch, on)"
                >
                  <template #icon><component :is="CHANNEL_ICON[ch]" weight="duotone" :size="16" /></template>
                  {{ CHANNEL_LABEL[ch] }}
                </n-tag>
              </template>
              Configúralo en el .env del servidor
            </n-tooltip>
          </div>
        </n-form-item>
      </section>
    </n-form>

    <template #footer>
      <div v-if="preview.length" class="preview" aria-live="polite">
        <img src="/logo-192.png" alt="" width="32" height="32" class="avatar" />
        <div class="bubbles">
          <p v-for="(m, i) in preview.slice(0, MAX_PREVIEW)" :key="i" class="bubble">{{ m }}</p>
          <span v-if="preview.length > MAX_PREVIEW" class="hint muted">y {{ preview.length - MAX_PREVIEW }} más</span>
        </div>
      </div>
      <div class="footer">
        <template v-if="editingId !== null">
          <label class="active">
            <n-switch v-model:value="form.active" size="small" />
            <span>{{ form.active ? 'Activo' : 'Pausado' }}</span>
          </label>
          <n-tooltip>
            <template #trigger>
              <n-button quaternary circle type="error" aria-label="Eliminar" @click="remove">
                <template #icon><PhTrash weight="duotone" /></template>
              </n-button>
            </template>
            Eliminar
          </n-tooltip>
          <n-tooltip>
            <template #trigger>
              <n-button quaternary circle aria-label="Enviar ahora" @click="sendNow">
                <template #icon><PhPaperPlaneTilt weight="duotone" /></template>
              </n-button>
            </template>
            Enviar ahora
          </n-tooltip>
        </template>
        <span class="spacer" />
        <n-button round @click="store.editor.show = false">Cancelar</n-button>
        <n-button type="primary" round strong :loading="saving" @click="save">
          <template #icon><PhCheck weight="bold" /></template>
          Guardar
        </n-button>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
.form {
  display: grid;
  gap: 20px;
}
.section {
  display: grid;
  gap: 16px;
}
h3 {
  display: flex;
  gap: 8px;
  align-items: center;
  margin: 0;
  color: var(--text-muted);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}
.section + .section {
  padding-top: 20px;
  border-top: 1px solid var(--divider);
}
.kinds {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
.kind {
  display: flex;
  gap: 8px;
  align-items: center;
  min-width: 0;
  padding: 8px 12px 8px 8px;
  border: 1px solid transparent;
  border-radius: 16px;
  background: var(--hover);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: transform 150ms ease, border-color 150ms ease, background 150ms ease;
}
.kind:hover {
  transform: scale(1.03);
}
.kind:active {
  transform: scale(0.97);
}
.kind:focus-visible {
  outline: 2px solid var(--purple);
  outline-offset: 2px;
}
.kind.on {
  border-color: var(--c);
  background: color-mix(in srgb, var(--c) 18%, transparent);
}
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  align-items: start;
}
.row.single {
  grid-template-columns: 1fr;
}
.grow {
  width: 100%;
}
.segmented {
  display: flex;
  flex-wrap: wrap;
}
.stack {
  display: grid;
  gap: 8px;
  width: 100%;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.day {
  justify-content: center;
  width: 34px;
  height: 34px;
  padding: 0;
}
.time {
  display: flex;
  gap: 4px;
  align-items: center;
}
.time :deep(.n-time-picker) {
  width: 104px;
}
.hint {
  font-size: 13px;
}
.section > .hint {
  margin-top: -8px;
}
.preview {
  display: flex;
  gap: 8px;
  align-items: flex-end;
  margin-bottom: 16px;
}
.avatar {
  flex: none;
}
.bubbles {
  display: grid;
  gap: 4px;
  min-width: 0;
}
.bubble {
  justify-self: start;
  max-width: 100%;
  margin: 0;
  padding: 8px 12px;
  border-radius: 16px 16px 16px 4px;
  background: var(--bubble);
  border: 1px solid var(--glass-border);
}
.footer {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.active {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-right: 4px;
  cursor: pointer;
}
.spacer {
  flex: 1;
}
@media (max-width: 560px) {
  .kinds {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .row {
    grid-template-columns: 1fr;
  }
}
</style>
