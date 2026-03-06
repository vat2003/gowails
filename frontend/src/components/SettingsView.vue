<template>
  <div class="settings">
    <header class="page-header">
      <h1 class="page-title">Settings</h1>
      <p class="page-sub">Cấu hình API keys và model Gemini</p>
    </header>

    <div class="settings-body">

      <!-- ── API Keys Card ─────────────────────────────────────── -->
      <div class="settings-card">
        <div class="card-head">
          <h2 class="section-title">API Keys</h2>
          <button class="btn btn-ghost btn-sm" @click="addKey">
            + Thêm key
          </button>
        </div>

        <p class="field-hint" style="margin-top: -10px">
          Key đang dùng (●) sẽ được chọn tự động khi dịch.
          Lấy key tại
          <a href="https://aistudio.google.com/app/apikey" target="_blank">aistudio.google.com</a>
        </p>

        <!-- Empty state -->
        <div v-if="cfg.api_keys.length === 0" class="empty-keys">
          Chưa có API key nào. Nhấn "+ Thêm key" để bắt đầu.
        </div>

        <!-- Key list -->
        <div v-else class="key-list">
          <div
            v-for="(entry, idx) in cfg.api_keys"
            :key="entry.id"
            class="key-row"
            :class="{ active: cfg.active_key_id === entry.id }"
          >
            <!-- Active indicator -->
            <button
              class="key-active-btn"
              :title="cfg.active_key_id === entry.id ? 'Đang dùng' : 'Chọn key này'"
              @click="setActive(entry.id)"
            >
              <span class="key-dot" :class="{ on: cfg.active_key_id === entry.id }" />
            </button>

            <div class="key-fields">
              <!-- Label -->
              <input
                v-model="entry.label"
                class="field-input key-label-input"
                placeholder="Tên (VD: Account 1)"
                spellcheck="false"
              />
              <!-- Key value -->
              <div class="input-wrap">
                <input
                  v-model="entry.value"
                  :type="visibleKeys[idx] ? 'text' : 'password'"
                  class="field-input key-value-input"
                  placeholder="AIza..."
                  autocomplete="off"
                  spellcheck="false"
                />
                <button class="toggle-eye" @click="toggleVisible(idx)">
                  {{ visibleKeys[idx] ? '🙈' : '👁' }}
                </button>
              </div>
            </div>

            <!-- Delete -->
            <button class="key-delete-btn" title="Xóa key này" @click="removeKey(idx)">
              ✕
            </button>
          </div>
        </div>
      </div>

      <!-- ── Model Card ─────────────────────────────────────────── -->
      <div class="settings-card">
        <h2 class="section-title">Model</h2>
        <div class="field">
          <select v-model="cfg.model" class="field-input field-select">
            <option v-for="m in MODELS" :key="m.id" :value="m.id">
              {{ m.label }}
            </option>
          </select>
          <p class="field-hint">{{ modelHint }}</p>
        </div>
      </div>

      <!-- ── Save Button ────────────────────────────────────────── -->
      <div class="form-footer">
        <button class="btn btn-primary" :disabled="saving" @click="save">
          <span v-if="saving" class="spinner" />
          {{ saving ? 'Đang lưu...' : '💾  Lưu cài đặt' }}
        </button>
        <span v-if="savedMsg" class="saved-msg">{{ savedMsg }}</span>
      </div>

      <!-- ── About Card ─────────────────────────────────────────── -->
      <div class="settings-card info-card">
        <h2 class="section-title">Về ứng dụng</h2>
        <p class="info-text">
          YT Translator sử dụng Gemini AI để dịch title và description YouTube
          sang nhiều ngôn ngữ cùng lúc, giúp tối ưu SEO đa ngôn ngữ.
        </p>
        <div class="info-row">
          <span class="info-key">Version</span>
          <span class="info-val">1.0.0</span>
        </div>
        <div class="info-row">
          <span class="info-key">Framework</span>
          <span class="info-val">Wails v2 + Vue 3</span>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { getConfig, saveConfig } from '../wails.js'

const MODELS = [
  { id: 'gemini-3-flash-preview',          label: 'Gemini 3 Flash Preview(2026)' },
  { id: 'gemini-2.0-flash-thinking', label: 'Gemini 2.0 Flash Thinking' },
  { id: 'gemini-1.5-pro',            label: 'Gemini 1.5 Pro (Chất lượng cao)' },
  { id: 'gemini-1.5-flash',          label: 'Gemini 1.5 Flash' },
]

const MODEL_HINTS = {
  'gemini-3-flash-preview':          'Cân bằng tốt giữa tốc độ và chất lượng. Khuyến nghị.',
  'gemini-2.0-flash-thinking': 'Suy luận sâu hơn, phù hợp nội dung phức tạp.',
  'gemini-1.5-pro':            'Chất lượng dịch tốt nhất, nhưng chậm hơn và tốn quota.',
  'gemini-1.5-flash':          'Nhanh và tiết kiệm, chất lượng khá tốt.',
}

const cfg = ref({
  api_keys:      [],
  active_key_id: '',
  model:         'gemini-3-flash-preview',
})

const visibleKeys = reactive({})
const saving      = ref(false)
const savedMsg    = ref('')

const modelHint = computed(() => MODEL_HINTS[cfg.value.model] || '')

onMounted(async () => {
  const loaded = await getConfig()

  // Migrate từ config cũ chỉ có api_key string
  if (loaded.api_key && !loaded.api_keys?.length) {
    const migrated = { id: uid(), label: 'Default', value: loaded.api_key }
    loaded.api_keys = [migrated]
    loaded.active_key_id = migrated.id
    delete loaded.api_key
  }

  cfg.value = {
    api_keys:      loaded.api_keys      ?? [],
    active_key_id: loaded.active_key_id ?? '',
    model:         loaded.model         ?? 'gemini-3-flash-preview',
  }
})

function uid() {
  return Math.random().toString(36).slice(2, 10)
}

function addKey() {
  const entry = { id: uid(), label: `Key ${cfg.value.api_keys.length + 1}`, value: '' }
  cfg.value.api_keys.push(entry)
  if (cfg.value.api_keys.length === 1) cfg.value.active_key_id = entry.id
}

function removeKey(idx) {
  const removed = cfg.value.api_keys.splice(idx, 1)[0]
  if (cfg.value.active_key_id === removed.id) {
    cfg.value.active_key_id = cfg.value.api_keys[0]?.id ?? ''
  }
  delete visibleKeys[idx]
}

function setActive(id) {
  cfg.value.active_key_id = id
}

function toggleVisible(idx) {
  visibleKeys[idx] = !visibleKeys[idx]
}

async function save() {
  const activeEntry = cfg.value.api_keys.find(k => k.id === cfg.value.active_key_id)
  if (!activeEntry?.value?.trim()) {
    savedMsg.value = '⚠ Key đang dùng chưa có giá trị!'
    setTimeout(() => (savedMsg.value = ''), 3000)
    return
  }
  saving.value = true
  try {
    await saveConfig(cfg.value)
    savedMsg.value = '✓ Đã lưu!'
    setTimeout(() => (savedMsg.value = ''), 2500)
  } catch (e) {
    savedMsg.value = 'Lỗi: ' + e
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.settings { padding: 32px 36px; }

.page-header { margin-bottom: 28px; }
.page-title {
  font-family: var(--font-head);
  font-size: 26px;
  font-weight: 800;
  letter-spacing: -0.5px;
}
.page-sub { color: var(--text2); font-size: 13px; margin-top: 3px; }

.settings-body {
  display: flex;
  flex-direction: column;
  gap: 20px;
  max-width: 600px;
}

.settings-card {
  background: var(--bg2);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 24px 28px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.section-title {
  font-family: var(--font-head);
  font-size: 15px;
  font-weight: 700;
}

.btn-sm { padding: 6px 14px; font-size: 12px; border-radius: 6px; }

.empty-keys {
  text-align: center;
  padding: 22px;
  color: var(--text3);
  font-size: 13px;
  border: 1px dashed var(--border);
  border-radius: 8px;
}

.key-list { display: flex; flex-direction: column; gap: 10px; }

.key-row {
  display: flex;
  align-items: center;
  gap: 10px;
  background: var(--bg3);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 14px;
  transition: border-color 0.15s;
}
.key-row.active {
  border-color: rgba(230, 57, 70, 0.5);
  background: rgba(230, 57, 70, 0.05);
}

.key-active-btn {
  background: none;
  border: none;
  cursor: pointer;
  padding: 4px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
}

.key-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--bg2);
  border: 2px solid var(--text3);
  transition: all 0.15s;
  display: block;
}
.key-dot.on {
  background: var(--accent);
  border-color: var(--accent);
  box-shadow: 0 0 6px var(--accent);
}

.key-fields {
  display: flex;
  flex-direction: column;
  gap: 7px;
  flex: 1;
  min-width: 0;
}

.key-label-input {
  font-size: 12px;
  padding: 6px 10px;
  color: var(--text2);
}

.key-value-input {
  font-family: var(--font-mono);
  font-size: 12px;
  letter-spacing: 0.5px;
  padding: 7px 36px 7px 10px;
}

.key-delete-btn {
  background: none;
  border: 1px solid transparent;
  border-radius: 6px;
  color: var(--text3);
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  cursor: pointer;
  font-size: 11px;
  flex-shrink: 0;
  transition: all 0.15s;
}
.key-delete-btn:hover {
  border-color: var(--accent);
  color: var(--accent2);
  background: rgba(230,57,70,0.1);
}

.input-wrap { position: relative; }
.input-wrap .field-input { padding-right: 36px; }

.toggle-eye {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  background: none;
  border: none;
  cursor: pointer;
  font-size: 13px;
  opacity: 0.6;
}
.toggle-eye:hover { opacity: 1; }

.field { display: flex; flex-direction: column; gap: 8px; }

.field-select {
  appearance: none;
  cursor: pointer;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='8' viewBox='0 0 12 8'%3E%3Cpath d='M1 1l5 5 5-5' stroke='%238888a0' stroke-width='1.5' fill='none' stroke-linecap='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 14px center;
  padding-right: 38px;
}

.field-hint { font-size: 12px; color: var(--text3); line-height: 1.6; }
.field-hint a { color: var(--accent2); text-decoration: none; }
.field-hint a:hover { text-decoration: underline; }

.form-footer { display: flex; align-items: center; gap: 14px; }

.saved-msg {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--success);
}

.info-card { gap: 14px; }
.info-text { font-size: 13px; color: var(--text2); line-height: 1.6; }
.info-row { display: flex; align-items: center; gap: 12px; font-size: 13px; }
.info-key {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text3);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  width: 80px;
}
.info-val { color: var(--text2); }

.spinner {
  width: 13px; height: 13px;
  border: 2px solid rgba(255,255,255,0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  display: inline-block;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>