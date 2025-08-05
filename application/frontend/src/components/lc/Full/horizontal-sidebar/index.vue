<script setup lang="ts">
//import { ref, shallowRef } from 'vue';
import { useDisplay } from 'vuetify';
import { useCustomizerStore } from '@/stores/customizer';
import { useSistemstore } from "@/stores/sistemStore";

//import HorizontalItems from './horizontalItems';
const customizer = useCustomizerStore();
//const sidebarMenu = shallowRef(HorizontalItems);
const { mdAndUp } = useDisplay();

const storeSistem = useSistemstore();

onMounted(async () => {
  
});

</script>

<template>
    <template v-if="mdAndUp">
        <div class="horizontalMenu  bg-surface position-relative ">
            <div :class="customizer.boxed ? 'maxWidth' : 'px-6'">
                <ul class="gap-1 horizontal-navbar mx-lg-0 mx-3">
                    <!---Menu Loop -->
                    <li v-for="(item, i) in storeSistem.dataNavMenu" :key="i" class="navItem">
                        <!---If Has Child -->
                        <LcFullHorizontalSidebarNavCollapse :item="item" :level="0" v-if="item.header == '' && item.children && item.children.length > 0" />
                        <!---Single Item-->
                        <LcFullHorizontalSidebarNavItem :item="item" v-else-if="item.header == '' && item.children?.length == 0" />
                        <!---End Single Item-->
                    </li>
                </ul>
            </div>    
        </div>
    </template>
    <div v-else class="mobile-menu">
        <LcFullVerticalSidebar />
    </div>
</template>
<style lang="scss"></style>
