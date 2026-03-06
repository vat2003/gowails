// Wails auto-generates bindings tại wailsjs/go/main/App.js
// Import trực tiếp từ đó thay vì gọi window.go thủ công.
//
// Khi chạy `wails dev` hoặc `wails build`, các file này có sẵn.
// Khi chạy `npm run dev` thuần (không qua Wails), chúng KHÔNG tồn tại
// nên chúng ta dùng mock functions thay thế.

let _GetConfig, _SaveConfig, _Translate, _ExportToFile

try {
  // Runtime import — chỉ resolve được khi chạy trong Wails
  const AppBindings = await import('../wailsjs/go/main/App')
  _GetConfig    = AppBindings.GetConfig
  _SaveConfig   = AppBindings.SaveConfig
  _Translate    = AppBindings.Translate
  _ExportToFile = AppBindings.ExportToFile
} catch {
  // ── Mock mode (npm run dev thuần, không có Wails) ──────────────────────
  console.warn('[wails.js] Wails bindings not found — using mock mode')

  _GetConfig = async () => ({
    api_key: '',
    model: 'gemini-3-flash-preview ',
  })

  _SaveConfig = async (cfg) => {
    console.log('[mock] SaveConfig', cfg)
  }

  _Translate = async (req) => {
    await new Promise(r => setTimeout(r, 1400))
    const data = {}
    for (const lang of req.languages) {
      data[lang] = {
        title: `[${lang.toUpperCase()}] ${req.title}`,
        description: `[${lang.toUpperCase()}] ${req.description.substring(0, 120)}...`,
      }
    }
    return { data }
  }

  _ExportToFile = async (data) => {
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `translation_${Date.now()}.json`
    a.click()
    return a.download
  }
}

export const getConfig    = () => _GetConfig()
export const saveConfig   = (cfg) => _SaveConfig(cfg)
export const translate    = (req) => _Translate(req)
export const exportToFile = (data) => _ExportToFile(data)