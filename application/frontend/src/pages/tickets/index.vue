<script setup lang="ts">
import { ref } from 'vue';
// common components
import BaseBreadcrumb from '@/components/shared/BaseBreadcrumb.vue';
import TicketList from '@/views/tickets/TicketList.vue';



const page = ref({ title: "Setup Komponen" });
const breadcrumbs = ref([
  {
    text: "Setup",
    disabled: false,
    href: "#",
  },
  {
    text: "Setup Komponen",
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
    
    <TicketList/>
   
</template>


