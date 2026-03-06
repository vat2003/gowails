<template>
  <div class="app-shell">
    <!-- Sidebar Nav -->
    <aside class="sidebar">
      <div class="logo">
        <span class="logo-icon">▶</span>
        <span class="logo-text">YT<br/>Trans</span>
      </div>

      <nav class="nav">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          class="nav-item"
          :class="{ active: activeTab === tab.id, disabled: tab.soon }"
          @click="switchTab(tab.id)"
        >
          <span class="nav-icon">{{ tab.icon }}</span>
          <span class="nav-label">{{ tab.label }}</span>
          <span v-if="tab.soon" class="nav-badge">Soon</span>
        </button>
      </nav>

      <div class="sidebar-bottom">
        <button
          class="nav-item"
          :class="{ active: activeTab === 'settings' }"
          @click="switchTab('settings')"
        >
          <span class="nav-icon">⚙</span>
          <span class="nav-label">Settings</span>
        </button>
      </div>
    </aside>

    <!-- Main Content -->
    <!--
      Lazy-mount strategy:
      - v-if="visited.has(tab.id)"  → chỉ mount lần đầu khi user vào tab
      - v-show="activeTab === tab.id" → sau đó chỉ ẩn/hiện, không destroy
      → data, state, scroll đều được giữ nguyên khi đổi tab
    -->
    <main class="main-content">
      <TranslatorView
        v-if="visited.has('translator')"
        v-show="activeTab === 'translator'"
      />
      <PlaceholderView
        v-if="visited.has('bulk')"
        v-show="activeTab === 'bulk'"
        :tab="tabs.find(t => t.id === 'bulk')"
      />
      <PlaceholderView
        v-if="visited.has('history')"
        v-show="activeTab === 'history'"
        :tab="tabs.find(t => t.id === 'history')"
      />
      <PlaceholderView
        v-if="visited.has('templates')"
        v-show="activeTab === 'templates'"
        :tab="tabs.find(t => t.id === 'templates')"
      />
      <SettingsView
        v-if="visited.has('settings')"
        v-show="activeTab === 'settings'"
      />
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import TranslatorView  from './components/TranslatorView.vue'
import SettingsView    from './components/SettingsView.vue'
import PlaceholderView from './components/PlaceholderView.vue'

const tabs = [
  { id: 'translator', icon: '🌐', label: 'Translator' },
  { id: 'bulk',       icon: '📦', label: 'Bulk Import' },
  { id: 'history',    icon: '🕓', label: 'History',   soon: true },
  { id: 'templates',  icon: '📋', label: 'Templates', soon: true },
]

// Tab mặc định được thêm vào visited ngay từ đầu
const activeTab = ref('translator')
const visited   = ref(new Set(['translator']))

function switchTab(id) {
  const tab = tabs.find(t => t.id === id) ?? { id } // settings không có trong tabs[]
  if (tab.soon) return                               // block tab "Coming Soon"
  visited.value.add(id)                             // lazy-mount: mount lần đầu
  activeTab.value = id
}
</script>

<style>
/* ── Reset & Base ─────────────────────────────────────────────── */
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

:root {
  --bg:         #0a0a0f;
  --bg2:        #111118;
  --bg3:        #18181f;
  --border:     #252530;
  --accent:     #e63946;
  --accent2:    #ff6b6b;
  --text:       #e8e8f0;
  --text2:      #8888a0;
  --text3:      #55556a;
  --success:    #2ec27e;
  --radius:     10px;
  --font-head:  'Syne', sans-serif;
  --font-body:  'DM Sans', sans-serif;
  --font-mono:  'DM Mono', monospace;
  --sidebar-w:  200px;
}

html, body {
  height: 100%;
  background: var(--bg);
  color: var(--text);
  font-family: var(--font-body);
  font-size: 14px;
  -webkit-font-smoothing: antialiased;
}

/* ── App Shell ────────────────────────────────────────────────── */
.app-shell {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

/* ── Sidebar ──────────────────────────────────────────────────── */
.sidebar {
  width: var(--sidebar-w);
  background: var(--bg2);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  padding: 24px 12px 20px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 8px 28px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 20px;
}

.logo-icon {
  width: 32px;
  height: 32px;
  background: var(--accent);
  border-radius: 8px;
  display: grid;
  place-items: center;
  font-size: 13px;
  flex-shrink: 0;
}

.logo-text {
  font-family: var(--font-head);
  font-weight: 800;
  font-size: 15px;
  line-height: 1.2;
  letter-spacing: 0.5px;
}

.nav { display: flex; flex-direction: column; gap: 4px; flex: 1; }

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 8px;
  border: none;
  background: transparent;
  color: var(--text2);
  cursor: pointer;
  font-family: var(--font-body);
  font-size: 13.5px;
  font-weight: 500;
  width: 100%;
  text-align: left;
  transition: all 0.15s;
  position: relative;
}

.nav-item:hover:not(.disabled) { background: var(--bg3); color: var(--text); }
.nav-item.active { background: rgba(230, 57, 70, 0.15); color: var(--accent2); }
.nav-item.disabled { opacity: 0.45; cursor: default; }

.nav-icon { font-size: 15px; width: 20px; text-align: center; }
.nav-label { flex: 1; }

.nav-badge {
  font-size: 9px;
  font-family: var(--font-mono);
  background: var(--bg3);
  border: 1px solid var(--border);
  color: var(--text3);
  padding: 2px 5px;
  border-radius: 4px;
  letter-spacing: 0.5px;
}

.sidebar-bottom {
  border-top: 1px solid var(--border);
  padding-top: 12px;
}

/* ── Main Content ─────────────────────────────────────────────── */
.main-content {
  flex: 1;
  overflow-y: auto;
  background: var(--bg);
}

/* ── Scrollbar ────────────────────────────────────────────────── */
::-webkit-scrollbar { width: 5px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: var(--border); border-radius: 4px; }

/* ── Shared form styles ───────────────────────────────────────── */
.field-label {
  display: block;
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text2);
  letter-spacing: 0.8px;
  text-transform: uppercase;
  margin-bottom: 7px;
}

.field-input, .field-textarea {
  width: 100%;
  background: var(--bg2);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  color: var(--text);
  font-family: var(--font-body);
  font-size: 14px;
  padding: 10px 14px;
  transition: border-color 0.15s;
  outline: none;
  resize: none;
}
.field-input:focus, .field-textarea:focus { border-color: var(--accent); }
.field-textarea { line-height: 1.6; }

.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  border-radius: 8px;
  border: none;
  font-family: var(--font-head);
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  letter-spacing: 0.4px;
  transition: all 0.15s;
}
.btn:disabled { opacity: 0.5; cursor: default; }

.btn-primary {
  background: var(--accent);
  color: #fff;
}
.btn-primary:hover:not(:disabled) { background: var(--accent2); transform: translateY(-1px); }

.btn-ghost {
  background: var(--bg3);
  border: 1px solid var(--border);
  color: var(--text2);
}
.btn-ghost:hover:not(:disabled) { color: var(--text); border-color: var(--text3); }
</style>