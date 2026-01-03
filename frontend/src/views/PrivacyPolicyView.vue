<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <div class="legal-page">
    <div class="page-header text-center">
      <h1>{{ t('footer.privacy') }}</h1>
    </div>
    
    <div class="content-section card">
      <h2>Datenschutzerklärung</h2>
      <p>Stand: Dezember 2024</p>
      
      <div class="divider"></div>
      
      <h3>1. Datenschutz auf einen Blick</h3>
      <h4>Allgemeine Hinweise</h4>
      <p>
        Die folgenden Hinweise geben einen einfachen Überblick darüber, was mit Ihren personenbezogenen Daten passiert, 
        wenn Sie unsere Website besuchen. Personenbezogene Daten sind alle Daten, mit denen Sie persönlich identifiziert 
        werden können.
      </p>
      
      <div class="divider"></div>
      
      <h3>2. Datenerfassung auf unserer Website</h3>
      <h4>Wer ist verantwortlich für die Datenerfassung?</h4>
      <p>
        Die Datenverarbeitung auf dieser Website erfolgt durch den Websitebetreiber.
      </p>
      
      <div class="divider"></div>
      
      <h3>3. Ihre Rechte</h3>
      <p>
        Sie haben jederzeit das Recht unentgeltlich Auskunft über Herkunft, Empfänger und Zweck Ihrer gespeicherten 
        personenbezogenen Daten zu erhalten. Sie haben außerdem ein Recht, die Berichtigung, Sperrung oder Löschung 
        dieser Daten zu verlangen.
      </p>
      
      <div class="divider"></div>
      
      <h3>4. Analyse-Tools und Tools von Drittanbietern</h3>
      <p>
        Beim Besuch unserer Website kann Ihr Surf-Verhalten statistisch ausgewertet werden. Das geschieht vor allem 
        mit Cookies und mit sogenannten Analyseprogrammen.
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
  margin-bottom: var(--space-2);
}

.content-section h4 {
  margin: var(--space-4) 0 var(--space-2);
  font-size: var(--text-base);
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
