<script setup lang="ts">
import { ref } from 'vue';
// common components
import BaseBreadcrumb from '@/components/shared/BaseBreadcrumb.vue';

import PengajuanList from '@/views/pengajuan/PengajuanList.vue';

const page = ref({ title: "Pengajuan" });
const breadcrumbs = ref([
  {
    text: "Pengajuan",
    disabled: false,
    href: "#",
  },
  {
    text: "List Pengajuan",
    disabled: true,
    href: "#",
  },
]);
</script>

<template>
    <!-- ---------------------------------------------------- -->
    <!-- Table Basic -->
    <!-- ---------------------------------------------------- -->
    <BaseBreadcrumb :title="page.title" :breadcrumbs="breadcrumbs"></BaseBreadcrumb>
    
    <PengajuanList/>
   
</template>


