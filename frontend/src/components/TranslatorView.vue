<template>
  <div class="translator">
    <!-- Header -->
    <header class="page-header">
      <div>
        <h1 class="page-title">Translator</h1>
        <p class="page-sub">Dịch YouTube metadata sang nhiều ngôn ngữ</p>
      </div>
    </header>

    <div class="layout">
      <!-- Left: Input Panel -->
      <section class="panel panel-input">
        <!-- Title -->
        <div class="field">
          <label class="field-label">Title</label>
          <input
            v-model="title"
            class="field-input"
            placeholder="Tiêu đề video YouTube..."
            maxlength="200"
          />
          <div class="char-count" :class="{ warn: title.length > 90 }">
            {{ title.length }} / 100
          </div>
        </div>

        <!-- Description -->
        <div class="field">
          <label class="field-label">Description</label>
          <textarea
            v-model="description"
            class="field-textarea"
            rows="10"
            placeholder="Mô tả video YouTube..."
          />
          <div class="char-count" :class="{ warn: description.length > 4800 }">
            {{ description.length }} / 5000
          </div>
        </div>

        <!-- Languages -->
        <div class="field">
          <label class="field-label">Ngôn ngữ đích</label>
          <div class="lang-grid">
            <button
              v-for="lang in LANGUAGES"
              :key="lang.code"
              class="lang-chip"
              :class="{ selected: selectedLangs.includes(lang.code) }"
              @click="toggleLang(lang.code)"
            >
              <span class="lang-flag">{{ lang.flag }}</span>
              <span class="lang-name">{{ lang.name }}</span>
            </button>
          </div>
          <div class="lang-actions">
            <button class="btn-link" @click="selectAll">Tất cả</button>
            <button class="btn-link" @click="selectedLangs = []">Xóa</button>
            <span class="lang-count">{{ selectedLangs.length }} đã chọn</span>
          </div>
        </div>

        <!-- Action -->
        <button
          class="btn btn-primary translate-btn"
          :disabled="loading || !canTranslate"
          @click="doTranslate"
        >
          <span v-if="loading" class="spinner" />
          <span>{{ loading ? 'Đang dịch...' : '🌐  Dịch ngay' }}</span>
        </button>

        <div v-if="error" class="error-box">{{ error }}</div>
      </section>

      <!-- Right: Results Panel -->
      <section class="panel panel-results">
        <div v-if="!results" class="empty-state">
          <div class="empty-icon">🌐</div>
          <p>Kết quả dịch sẽ hiện ở đây</p>
        </div>

        <template v-else>
          <div class="results-header">
            <span class="results-count">{{ Object.keys(results).length }} ngôn ngữ</span>
            <div class="results-actions">
              <button class="btn btn-ghost" @click="copyAll">📋 Copy tất cả</button>
              <button class="btn btn-ghost" @click="doExport">💾 Export JSON</button>
            </div>
          </div>

          <div class="results-list">
            <div
              v-for="(item, lang) in results"
              :key="lang"
              class="result-card"
            >
              <!-- Card Header: chỉ hiện tên ngôn ngữ, không có nút copy tổng -->
              <div class="card-header">
                <span class="card-flag">{{ langInfo(lang).flag }}</span>
                <span class="card-lang-name">{{ langInfo(lang).name }}</span>
                <span class="card-code">{{ lang }}</span>
              </div>

              <!-- Title -->
              <div class="card-section">
                <div class="card-section-header">
                  <span class="card-section-label">Title</span>
                  <button
                    class="copy-btn"
                    :class="{ copied: copiedKey === lang + '_title' }"
                    @click="copyTitle(lang, item.title)"
                    title="Copy title"
                  >
                    {{ copiedKey === lang + '_title' ? '✓' : '📋' }}
                    <span class="copy-btn-label">{{ copiedKey === lang + '_title' ? 'Copied' : 'Copy' }}</span>
                  </button>
                </div>
                <div class="card-text card-title">{{ item.title }}</div>
                <div class="card-chars" :class="{ warn: item.title.length > 90 }">
                  {{ item.title.length }} / 100
                </div>
              </div>

              <!-- Description -->
              <div class="card-section">
                <div class="card-section-header">
                  <span class="card-section-label">Description</span>
                  <button
                    class="copy-btn"
                    :class="{ copied: copiedKey === lang + '_desc' }"
                    @click="copyDescription(lang, item.description)"
                    title="Copy description"
                  >
                    {{ copiedKey === lang + '_desc' ? '✓' : '📋' }}
                    <span class="copy-btn-label">{{ copiedKey === lang + '_desc' ? 'Copied' : 'Copy' }}</span>
                  </button>
                </div>
                <div class="card-text card-desc" :class="{ expanded: expanded[lang] }">
                  {{ item.description }}
                </div>
                <div class="card-footer">
                  <div class="card-chars">{{ item.description.length }} / 5000</div>
                  <button class="btn-link" @click="toggleExpand(lang)">
                    {{ expanded[lang] ? 'Thu gọn ↑' : 'Xem thêm ↓' }}
                  </button>
                </div>
              </div>

            </div>
          </div>
        </template>
      </section>
    </div>

    <!-- Toast -->
    <transition name="toast">
      <div v-if="toast" class="toast">{{ toast }}</div>
    </transition>
  </div>
</template>

<script setup>
import { ref, computed, reactive } from 'vue'
import { translate, exportToFile } from '../wails.js'

// ─── Constants ───────────────────────────────────────────────────────────────
const LANGUAGES = [
  { code: 'pt', name: 'Português',  flag: '🇧🇷' },
  { code: 'es', name: 'Español',    flag: '🇪🇸' },
  { code: 'fr', name: 'Français',   flag: '🇫🇷' },
  { code: 'de', name: 'Deutsch',    flag: '🇩🇪' },
  { code: 'nl', name: 'Nederlands', flag: '🇳🇱' },
  { code: 'sv', name: 'Svenska',    flag: '🇸🇪' },
  { code: 'ru', name: 'Русский',    flag: '🇷🇺' },
  { code: 'ja', name: '日本語',      flag: '🇯🇵' },
  { code: 'ko', name: '한국어',      flag: '🇰🇷' },
  { code: 'zh', name: '中文',        flag: '🇨🇳' },
  { code: 'ar', name: 'العربية',    flag: '🇸🇦' },
  { code: 'hi', name: 'हिन्दी',     flag: '🇮🇳' },
  { code: 'tr', name: 'Türkçe',     flag: '🇹🇷' },
  { code: 'it', name: 'Italiano',   flag: '🇮🇹' },
  { code: 'pl', name: 'Polski',     flag: '🇵🇱' },
  { code: 'vi', name: 'Tiếng Việt', flag: '🇻🇳' },
]

const langMap  = Object.fromEntries(LANGUAGES.map(l => [l.code, l]))
const langInfo = code => langMap[code] || { flag: '🌐', name: code }

// ─── State ───────────────────────────────────────────────────────────────────
const title         = ref('')
const description   = ref('')
const selectedLangs = ref(['pt', 'es', 'fr', 'de', 'nl', 'sv', 'ru', 'ja', 'ko'])
const loading       = ref(false)
const error         = ref('')
const results       = ref(null)
const copiedKey     = ref('')   // e.g. "pt_title" | "pt_desc"
const toast         = ref('')
const expanded      = reactive({})

const canTranslate = computed(() =>
  title.value.trim() && description.value.trim() && selectedLangs.value.length > 0
)

// ─── Methods ─────────────────────────────────────────────────────────────────
function toggleLang(code) {
  const i = selectedLangs.value.indexOf(code)
  if (i >= 0) selectedLangs.value.splice(i, 1)
  else selectedLangs.value.push(code)
}

function selectAll() {
  selectedLangs.value = LANGUAGES.map(l => l.code)
}

async function doTranslate() {
  error.value   = ''
  loading.value = true
  results.value = null
  try {
    const res = await translate({
      title: title.value,
      description: description.value,
      languages: selectedLangs.value,
    })
    if (res.error) error.value = res.error
    else results.value = res.data
  } catch (e) {
    error.value = String(e)
  } finally {
    loading.value = false
  }
}

async function doExport() {
  if (!results.value) return
  try {
    const path = await exportToFile(results.value)
    showToast(`✓ Đã lưu: ${path}`)
  } catch {
    showToast('Lỗi khi xuất file')
  }
}

function copyTitle(lang, text) {
  navigator.clipboard.writeText(text)
  flashCopy(lang + '_title', `✓ Đã copy TITLE [${lang.toUpperCase()}]`)
}

function copyDescription(lang, text) {
  navigator.clipboard.writeText(text)
  flashCopy(lang + '_desc', `✓ Đã copy DESCRIPTION [${lang.toUpperCase()}]`)
}

function flashCopy(key, msg) {
  copiedKey.value = key
  showToast(msg)
  setTimeout(() => { if (copiedKey.value === key) copiedKey.value = '' }, 2000)
}

function copyAll() {
  if (!results.value) return
  const lines = Object.entries(results.value).map(([lang, item]) =>
    `=== ${lang.toUpperCase()} ===\nTITLE:\n${item.title}\n\nDESCRIPTION:\n${item.description}`
  )
  navigator.clipboard.writeText(lines.join('\n\n'))
  showToast('✓ Đã copy tất cả')
}

function toggleExpand(lang) {
  expanded[lang] = !expanded[lang]
}

function showToast(msg) {
  toast.value = msg
  setTimeout(() => (toast.value = ''), 2800)
}
</script>

<style scoped>
.translator {
  padding: 32px 36px;
  min-height: 100%;
  display: flex;
  flex-direction: column;
}

.page-header { margin-bottom: 28px; }

.page-title {
  font-family: var(--font-head);
  font-size: 26px;
  font-weight: 800;
  letter-spacing: -0.5px;
}

.page-sub {
  color: var(--text2);
  font-size: 13px;
  margin-top: 3px;
}

/* ── Two-column layout ──────────────────────────────────── */
.layout {
  display: grid;
  grid-template-columns: 420px 1fr;
  gap: 20px;
  align-items: start;
}

.panel {
  background: var(--bg2);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* ── Fields ─────────────────────────────────────────────── */
.field { display: flex; flex-direction: column; }

.char-count {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  text-align: right;
  margin-top: 5px;
}
.char-count.warn { color: var(--accent); }

/* ── Language Grid ──────────────────────────────────────── */
.lang-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.lang-chip {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--bg3);
  color: var(--text2);
  font-family: var(--font-body);
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s;
}
.lang-chip:hover { border-color: var(--text3); color: var(--text); }
.lang-chip.selected {
  background: rgba(230, 57, 70, 0.18);
  border-color: var(--accent);
  color: var(--accent2);
}

.lang-flag { font-size: 14px; }

.lang-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 10px;
}

.btn-link {
  background: none;
  border: none;
  color: var(--text2);
  font-family: var(--font-body);
  font-size: 12px;
  cursor: pointer;
  padding: 0;
  text-decoration: underline;
  text-underline-offset: 2px;
}
.btn-link:hover { color: var(--text); }

.lang-count {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text3);
  margin-left: auto;
}

/* ── Translate Button ───────────────────────────────────── */
.translate-btn {
  width: 100%;
  justify-content: center;
  padding: 13px;
  font-size: 14px;
  border-radius: 10px;
}

/* ── Error ──────────────────────────────────────────────── */
.error-box {
  background: rgba(230, 57, 70, 0.12);
  border: 1px solid rgba(230, 57, 70, 0.35);
  border-radius: 8px;
  padding: 12px 14px;
  color: var(--accent2);
  font-size: 13px;
  line-height: 1.5;
}

/* ── Results ────────────────────────────────────────────── */
.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--text3);
}
.empty-icon { font-size: 40px; margin-bottom: 12px; }

.results-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.results-count {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text3);
  text-transform: uppercase;
  letter-spacing: 0.7px;
}

.results-actions { display: flex; gap: 8px; flex-wrap: wrap; }

.results-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-right: 4px;
}

/* ── Result Card ────────────────────────────────────────── */
.result-card {
  background: var(--bg3);
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: hidden;
}

/* Header: flag + name + code tag — no copy button here */
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
  background: rgba(255,255,255,0.02);
}

.card-flag { font-size: 16px; flex-shrink: 0; }

.card-lang-name {
  font-family: var(--font-head);
  font-size: 13px;
  font-weight: 700;
}

.card-code {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  background: var(--bg2);
  border: 1px solid var(--border);
  padding: 2px 6px;
  border-radius: 4px;
  text-transform: uppercase;
}

/* Section row */
.card-section {
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
}
.card-section:last-child { border-bottom: none; }

/* Section header: label left, copy button right */
.card-section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.card-section-label {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  text-transform: uppercase;
  letter-spacing: 0.7px;
}

/* Unified copy button with text label */
.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg2);
  color: var(--text2);
  font-family: var(--font-mono);
  font-size: 11px;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
}
.copy-btn:hover {
  border-color: var(--accent);
  color: var(--accent2);
}
.copy-btn.copied {
  border-color: var(--success);
  color: var(--success);
}

.copy-btn-label { font-size: 10px; }

/* Card text */
.card-text {
  color: var(--text);
  font-size: 13.5px;
  line-height: 1.6;
}

.card-title { font-weight: 500; }

.card-desc {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  white-space: pre-line;
  text-align: left;
}
.card-desc.expanded {
  display: block;
  -webkit-line-clamp: unset;
}

.card-chars {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  margin-top: 5px;
}
.card-chars.warn { color: var(--accent); }

.panel-results {
  position: sticky;
  top: 0;
  max-height: 100vh;
  overflow-y: auto;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 6px;
}

/* ── Spinner ────────────────────────────────────────────── */
.spinner {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255,255,255,0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  flex-shrink: 0;
}
@keyframes spin { to { transform: rotate(360deg); } }

/* ── Toast ──────────────────────────────────────────────── */
.toast {
  position: fixed;
  bottom: 28px;
  left: 50%;
  transform: translateX(-50%);
  background: var(--bg3);
  border: 1px solid var(--border);
  color: var(--text);
  padding: 10px 22px;
  border-radius: 999px;
  font-family: var(--font-mono);
  font-size: 12px;
  z-index: 100;
  box-shadow: 0 4px 24px rgba(0,0,0,0.4);
  white-space: nowrap;
}

.toast-enter-active, .toast-leave-active { transition: all 0.25s; }
.toast-enter-from, .toast-leave-to { opacity: 0; transform: translateX(-50%) translateY(10px); }
</style>