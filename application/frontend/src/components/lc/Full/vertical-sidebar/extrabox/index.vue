<script setup lang="ts">
import { Icon } from '@iconify/vue';

defineProps<{ full_name: string, nip: string }>(

)

</script>

<template>
    <v-sheet rounded="md" color="lightprimary" class="pa-4  ExtraBox hide-menu">
        <div class="d-flex align-center justify-space-between">
            <v-avatar size="50">
                <img src="/images/profile/user6.jpg" width="50" alt="Mike Nielsen" />
            </v-avatar>
            <div>
                <h1 class="text-h6 d-flex align-center font-weight-semibold truncate-textx">{{ full_name }}</h1>
                <span class="text-subtitle-2 font-weight-medium text-grey100">{{ nip }}</span>
            </div>
            <div>
                <v-btn icon class="bg-lightprimary" flat  size="small">
                    <Icon icon="solar:logout-linear" class="text-primary" stroke-width="3" height="24" width="24" />
                </v-btn>
            </div>
        </div>
    </v-sheet>
</template>
<style lang="scss">
    .ExtraBox {
        position: relative;
    }

    .line-height-none {
        line-height: normal;
    }
    .truncate-text {
        max-width: 150px;
        overflow: hidden;
        white-space: nowrap;
        text-overflow: ellipsis;
    }
</style>
