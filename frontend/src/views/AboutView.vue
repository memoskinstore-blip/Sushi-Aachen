<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <div class="about-page">
    <div class="page-header text-center">
      <h1>{{ t('footer.impressum') }}</h1>
    </div>
    
    <div class="content-section card">
      <h2>SUSHI AACHEN</h2>
      <p class="tagline">{{ t('app.tagline') }}</p>
      
      <div class="divider"></div>
      
      <h3>联系方式</h3>
      <p>
        <strong>地址：</strong>Hauptstraße 123, 52062 Aachen, Germany<br>
        <strong>电话：</strong>+49 176 1234 5678<br>
        <strong>邮箱：</strong>info@sushi-aachen.de
      </p>
      
      <div class="divider"></div>
      
      <h3>营业时间</h3>
      <p>
        周一至周五: 11:30 - 14:30, 17:30 - 22:00<br>
        周六至周日: 12:00 - 22:30
      </p>
      
      <div class="divider"></div>
      
      <h3>关于我们</h3>
      <p>
        SUSHI AACHEN 致力于为顾客提供最正宗的日式料理体验。我们精选新鲜食材，
        传承日本料理精髓，让每一位顾客都能品尝到匠心制作的新鲜寿司。
      </p>
    </div>
  </div>
</template>

<style scoped>
.about-page {
  padding: var(--space-4) 0;
}

.page-header {
  margin-bottom: var(--space-10);
}

.page-header h1 {
  font-size: var(--text-3xl);
}

.content-section {
  max-width: 800px;
  margin: 0 auto;
  padding: var(--space-8);
}

.content-section h2 {
  font-size: var(--text-2xl);
  margin-bottom: var(--space-2);
}

.tagline {
  color: var(--color-accent);
  font-size: var(--text-lg);
}

.divider {
  height: 1px;
  background: rgba(255, 255, 255, 0.1);
  margin: var(--space-6) 0;
}

.content-section h3 {
  font-size: var(--text-lg);
  margin-bottom: var(--space-4);
  color: var(--color-accent);
}

.content-section p {
  line-height: 1.8;
  margin-bottom: var(--space-4);
}

.content-section p:last-child {
  margin-bottom: 0;
}
</style>
