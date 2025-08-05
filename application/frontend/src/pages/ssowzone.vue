<script setup lang="ts">
  import { useSistemstore } from "@/stores/sistemStore";

  const sessionStore = useSistemstore();

  const route = useRoute();
  const router = useRouter();
  
definePageMeta({ layout: 'blank' })
</script>

<template>
  <div class="auth-wrapper d-flex align-center justify-center pa-4">
    <div class="position-relative my-sm-16">
      <p>{{ sessionStore.errState }}</p>
    </div>
  </div>
</template>

<style lang="scss">

</style>
