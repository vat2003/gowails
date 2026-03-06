<template>
  <div class="placeholder">
    <div class="placeholder-content">
      <div class="placeholder-icon">{{ tab?.icon ?? '🚧' }}</div>
      <h2 class="placeholder-title">{{ tab?.label ?? 'Coming Soon' }}</h2>
      <p class="placeholder-desc">Tính năng này đang được phát triển và sẽ sớm ra mắt.</p>
    </div>
  </div>
</template>

<script setup>
defineProps({ tab: Object })
</script>

<style scoped>
.placeholder {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
.placeholder-content {
  text-align: center;
  color: var(--text3);
}
.placeholder-icon { font-size: 48px; margin-bottom: 16px; }
.placeholder-title {
  font-family: var(--font-head);
  font-size: 22px;
  font-weight: 700;
  color: var(--text2);
  margin-bottom: 8px;
}
.placeholder-desc { font-size: 13px; }
</style>