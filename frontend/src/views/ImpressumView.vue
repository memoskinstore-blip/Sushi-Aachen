<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <div class="legal-page">
    <div class="page-header text-center">
      <h1>{{ t('footer.impressum') }}</h1>
    </div>
    
    <div class="content-section card">
      <h2>Impressum</h2>
      
      <div class="divider"></div>
      
      <h3>Angaben gemäß TMG</h3>
      <p>
        SUSHI AACHEN<br>
        Hauptstraße 123<br>
        52062 Aachen<br>
        Deutschland
      </p>
      
      <div class="divider"></div>
      
      <h3>Kontakt</h3>
      <p>
        Telefon: +49 176 1234 5678<br>
        E-Mail: info@sushi-aachen.de
      </p>
      
      <div class="divider"></div>
      
      <h3>Vertreten durch</h3>
      <p>
        Geschäftsführer: Max Mustermann
      </p>
      
      <div class="divider"></div>
      
      <h3>Registergericht</h3>
      <p>
        Amtsgericht Aachen<br>
        HRB: 12345
      </p>
      
      <div class="divider"></div>
      
      <h3>Verantwortlich für den Inhalt</h3>
      <p>
        SUSHI AACHEN<br>
        Max Mustermann<br>
        Hauptstraße 123<br>
        52062 Aachen
      </p>
    </div>
  </div>
</template>

<style scoped>
.legal-page {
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
  margin-bottom: var(--space-6);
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
