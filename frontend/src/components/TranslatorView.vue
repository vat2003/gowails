<template>
  <div class="translator">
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
          ></textarea>
          <div class="char-count" :class="{ warn: description.length > 4800 }">
            {{ description.length }} / 5000
          </div>
        </div>
        <button
          class="btn btn-primary translate-btn"
          :disabled="loading || !canTranslate"
          @click="doTranslate"
        >
          <span v-if="loading" class="spinner"></span>
          <span>{{ loading ? 'Đang dịch...' : '🌐  Dịch ngay' }}</span>
        </button>
        <!-- Target Languages -->
        <div class="field">
          <label class="field-label">Ngôn ngữ đích (Target Languages)</label>
          <div class="field-help">
            Định dạng: <code>mã_ngôn_ngữ: Tên hiển thị</code> (mỗi ngôn ngữ 1 dòng)
          </div>
          <textarea
            v-model="languagesRaw"
            class="field-textarea field-textarea-mono"
            rows="8"
            placeholder="pt: Portuguese&#10;es: Spanish&#10;fr: French"
          >
          </textarea>
        </div>

        <!-- System Prompt -->
        <div class="field">
          <label class="field-label">System Prompt</label>
          <div class="field-help">
            Biến hỗ trợ:
            <code v-pre>{{ '{{TARGET_LIST}}' }}</code>,
            <code v-pre>{{ '{{OUTPUT_FORMAT}}' }}</code>,
            <code v-pre>{{ '{{TITLE}}' }}</code>,
            <code v-pre>{{ '{{DESC}}' }}</code>
          </div>
          <textarea
            v-model="systemPrompt"
            class="field-textarea field-textarea-mono"
            rows="12"
            placeholder="Nhập system prompt..."
          ></textarea>
        </div>

        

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

          <div class="results-grid">
            <div
              v-for="(item, lang) in results"
              :key="lang"
              class="result-card"
            >
              <div class="card-header">
                <div class="card-header-left">
                  <span class="card-flag">{{ langInfo(lang).flag }}</span>
                  <span class="card-lang-name">{{ langInfo(lang).name }}</span>
                  <span class="card-code">{{ lang }}</span>
                </div>

                <button
                  class="copy-btn copy-btn-all"
                  :class="{ copied: copiedKey === lang + '_all' }"
                  @click="copyLang(lang, item)"
                  title="Copy cả title và description"
                >
                  <span>{{ copiedKey === lang + '_all' ? '✓' : '📋' }}</span>
                  <span class="copy-btn-label">
                    {{ copiedKey === lang + '_all' ? 'Copied' : 'Copy all' }}
                  </span>
                </button>
              </div>

              <div class="card-body-grid">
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
                      <span>{{ copiedKey === lang + '_title' ? '✓' : '📋' }}</span>
                      <span class="copy-btn-label">
                        {{ copiedKey === lang + '_title' ? 'Copied' : 'Copy title' }}
                      </span>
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
                      <span>{{ copiedKey === lang + '_desc' ? '✓' : '📋' }}</span>
                      <span class="copy-btn-label">
                        {{ copiedKey === lang + '_desc' ? 'Copied' : 'Copy desc' }}
                      </span>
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
          </div>
        </template>
      </section>
    </div>

    <transition name="toast">
      <div v-if="toast" class="toast">{{ toast }}</div>
    </transition>
  </div>
</template>

<script setup>
import { ref, computed, reactive } from 'vue'
import { translate, exportToFile } from '../wails.js'

const DEFAULT_LANGUAGES = `pt: Portuguese (Bồ Đào Nha)
nl: Dutch (Hà Lan)
ko: Korean (Hàn Quốc)
ru: Russian (Nga)
ja: Japanese (Nhật Bản)
fr: French (Pháp)
sv: Swedish (Thụy Điển)
es: Spanish (Tây Ban Nha)
de: German (Đức)`

const DEFAULT_PROMPT = `You are a professional YouTube metadata translator.
Translate the following TITLE and DESCRIPTION into the specified TARGET LANGUAGES.

REQUIREMENTS:
- Preserve original meaning.
- Keep natural YouTube style.
- DO NOT add explanations.
- Title MUST be <= 100 characters.
- Description MUST be <= 5000 characters.
- Return ONLY valid JSON. Do not wrap JSON in markdown.
- Include ALL target languages.

TARGET LANGUAGES:
{{TARGET_LIST}}

OUTPUT FORMAT (STRICT):
{
{{OUTPUT_FORMAT}}
}

INPUT:
TITLE:
{{TITLE}}

DESCRIPTION:
{{DESC}}`

const title = ref('')
const description = ref('')
const languagesRaw = ref(DEFAULT_LANGUAGES)
const systemPrompt = ref(DEFAULT_PROMPT)

const loading = ref(false)
const error = ref('')
const results = ref(null)
const copiedKey = ref('')
const toast = ref('')
const expanded = reactive({})

const canTranslate = computed(() =>
  title.value.trim() &&
  description.value.trim() &&
  languagesRaw.value.trim() &&
  systemPrompt.value.trim()
)

function parseLanguages(raw) {
  const map = {}
  raw.split('\n').forEach(line => {
    const trimmed = line.trim()
    if (!trimmed) return

    const parts = trimmed.split(':')
    if (parts.length >= 2) {
      const code = parts[0].trim()
      const name = parts.slice(1).join(':').trim()
      if (code) map[code] = name || code
    }
  })
  return map
}

function langInfo(code) {
  const map = parseLanguages(languagesRaw.value)
  return {
    flag: '🌐',
    name: map[code] || code,
  }
}

async function doTranslate() {
  error.value = ''
  loading.value = true
  results.value = null

  try {
    const res = await translate({
      title: title.value,
      description: description.value,
      languagesRaw: languagesRaw.value,
      systemPrompt: systemPrompt.value,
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

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    try {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.setAttribute('readonly', '')
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
      return true
    } catch {
      return false
    }
  }
}

async function copyTitle(lang, text) {
  const ok = await copyText(text)
  if (ok) flashCopy(lang + '_title', `✓ Đã copy TITLE [${lang.toUpperCase()}]`)
  else showToast('Không thể copy')
}

async function copyDescription(lang, text) {
  const ok = await copyText(text)
  if (ok) flashCopy(lang + '_desc', `✓ Đã copy DESCRIPTION [${lang.toUpperCase()}]`)
  else showToast('Không thể copy')
}

async function copyLang(lang, item) {
  const text = `TITLE:\n${item.title}\n\nDESCRIPTION:\n${item.description}`
  const ok = await copyText(text)
  if (ok) flashCopy(lang + '_all', `✓ Đã copy [${lang.toUpperCase()}]`)
  else showToast('Không thể copy')
}

function flashCopy(key, msg) {
  copiedKey.value = key
  showToast(msg)
  setTimeout(() => {
    if (copiedKey.value === key) copiedKey.value = ''
  }, 2000)
}

async function copyAll() {
  if (!results.value) return
  const lines = Object.entries(results.value).map(([lang, item]) =>
    `=== ${lang.toUpperCase()} ===\nTITLE:\n${item.title}\n\nDESCRIPTION:\n${item.description}`
  )
  const ok = await copyText(lines.join('\n\n'))
  if (ok) showToast('✓ Đã copy tất cả')
  else showToast('Không thể copy')
}

function toggleExpand(lang) {
  expanded[lang] = !expanded[lang]
}

function showToast(msg) {
  toast.value = msg
  setTimeout(() => {
    toast.value = ''
  }, 2800)
}
</script>

<style scoped>
.translator {
  padding: 32px 36px;
  min-height: 100%;
  display: flex;
  flex-direction: column;
}

.page-header {
  margin-bottom: 28px;
}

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

.layout {
  display: grid;
  grid-template-columns: minmax(360px, 420px) minmax(0, 1fr);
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

.field {
  display: flex;
  flex-direction: column;
}

.field-help {
  font-size: 12px;
  color: var(--text3);
  margin-top: 2px;
  margin-bottom: 8px;
  line-height: 1.5;
}

.field-help code {
  font-family: var(--font-mono);
  font-size: 11px;
  background: var(--bg3);
  border: 1px solid var(--border);
  border-radius: 5px;
  padding: 2px 6px;
}

.field-input,
.field-textarea {
  width: 100%;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg3);
  color: var(--text);
  padding: 12px 14px;
  font: inherit;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
  box-sizing: border-box;
}

.field-input:focus,
.field-textarea:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px rgba(230, 57, 70, 0.08);
}

.field-textarea {
  resize: vertical;
  line-height: 1.55;
}

.field-textarea-mono {
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.55;
}

.char-count {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  text-align: right;
  margin-top: 5px;
}

.char-count.warn {
  color: var(--accent);
}

.translate-btn {
  width: 100%;
  justify-content: center;
  padding: 13px;
  font-size: 14px;
  border-radius: 10px;
}

.error-box {
  background: rgba(230, 57, 70, 0.12);
  border: 1px solid rgba(230, 57, 70, 0.35);
  border-radius: 8px;
  padding: 12px 14px;
  color: var(--accent2);
  font-size: 13px;
  line-height: 1.5;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--text3);
}

.empty-icon {
  font-size: 40px;
  margin-bottom: 12px;
}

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

.results-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.results-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  padding-right: 4px;
}

.result-card {
  background: var(--bg3);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  min-width: 0;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.02);
}

.card-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex-wrap: wrap;
}

.card-flag {
  font-size: 16px;
  flex-shrink: 0;
}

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

.card-section {
  padding: 12px 14px;
  min-width: 0;
}

.card-body-grid .card-section:first-child {
  border-right: 1px solid var(--border);
}

.card-section:last-child {
  border-bottom: none;
}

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

.card-body-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg2);
  color: var(--text2);
  font-family: var(--font-mono);
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
  min-height: 36px;
}

.copy-btn:hover {
  border-color: var(--accent);
  color: var(--accent2);
}

.copy-btn.copied {
  border-color: var(--success);
  color: var(--success);
}

.copy-btn-label {
  font-size: 11px;
}

.copy-btn-all {
  min-width: 108px;
  justify-content: center;
}

.card-text {
  color: var(--text);
  font-size: 14px;
  line-height: 1.7;
  word-break: break-word;
}

.card-title {
  font-weight: 500;
}

.card-desc {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  line-clamp: none;
  -webkit-box-orient: vertical;
  overflow: hidden;
  white-space: pre-line;
  text-align: left;
}

.card-desc.expanded {
  display: block;
  -webkit-line-clamp: unset;
  line-clamp: none;
}

.card-chars {
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text3);
  margin-top: 5px;
}

.card-chars.warn {
  color: var(--accent);
}

.panel-results {
  position: sticky;
  top: 16px;
  max-height: calc(100vh - 32px);
  overflow-y: auto;
}

.results-header {
  position: sticky;
  top: 0;
  z-index: 5;
  background: var(--bg2);
  padding-bottom: 10px;
  margin-bottom: 4px;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 6px;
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

.btn-link:hover {
  color: var(--text);
}

.spinner {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  flex-shrink: 0;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 1400px) {
  .results-grid {
    grid-template-columns: 1fr;
  }

  .card-body-grid {
    grid-template-columns: 1fr;
  }

  .card-body-grid .card-section:first-child {
    border-right: none;
    border-bottom: 1px solid var(--border);
  }
}

@media (max-width: 980px) {
  .layout {
    grid-template-columns: 1fr;
  }

  .panel-results {
    position: static;
    max-height: none;
    overflow: visible;
  }
}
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
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.4);
  white-space: nowrap;
}

.toast-enter-active,
.toast-leave-active {
  transition: all 0.25s;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(10px);
}
</style>