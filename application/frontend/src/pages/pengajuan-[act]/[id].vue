<script setup lang="ts">

import DetailPengajuan from '@/views/pengajuan/PengajuanDetail.vue';

const route = useRoute()
const newarr = (route.params as { act: string }).act
const menu = route.name.split("-", 1)[0];

onMounted(async () => {
  //sysStore.changeNav(menu)
})
</script>

<template>
  
  <VRow>
    <VCol
      cols="12"
      md="12"
      sm="12"
      order="3"
    >
      <DetailPengajuan v-if="newarr === 'detail'" />
      <p v-else>
        Halaman tidak ditemukan!
      </p>
    </VCol>
  </VRow>
</template>
