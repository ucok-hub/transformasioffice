<script setup lang="ts">
import { ref, onMounted, computed, watch } from "vue";

import { useSistemstore } from "@/stores/sistemStore";
import { usePengajuanstore } from "@/stores/pengajuanStore";

import { EditIcon, PlusIcon, XIcon, PencilMinusIcon, TrashIcon, SquareRoundedPlusIcon, SettingsIcon } from 'vue-tabler-icons';

  const searchValue = ref("");
  
  const search = ref();
  const dialog = ref(false);
  const editedIndex = ref(-1);
  const formTitle = computed(() => {
    return editedIndex.value === -1 ? 'New Item' : 'Edit Item';
  });

  const storeSistem = useSistemstore();
  const storePengajuan = usePengajuanstore();

  const headers = ref([
    { title: 'No', key: 'id' },
    { title: 'Tgl Pengajuan', key: 'tgl_pengajuan' },
    { title: 'Nama', key: 'nama' },
    { title: 'Unit Kerja', key: 'unit_kerja' },
    { title: 'Tgl Target', key: 'tgl_target' },
    { title: 'Stage', key: 'stage' },
    { title: 'Actions', key: 'actions', sortable: false }
  ]);

  onMounted(async () => {
    storeSistem.tipemenu = 'pengajuan'
    await storePengajuan.fetchMockApi('/api/data/pengajuan/ListPengajuan');
  });
</script>

<template>
  <v-card class="overflow-hidden mb-7" elevation="0" >
    <v-card-text class="pa-6">
        <v-data-table
            class=" rounded-md datatabels productlist"
            :headers="headers"
            :items="storePengajuan.listPengajuan"
            v-model:search="search" 
            items-per-page="5"
            item-value="product"
            color="primary"
            :sort-by="[{ key: 'id', order: 'asc' }]"
        >
            <template v-slot:top>
                <v-toolbar class="productlist-table bg-transparent" flat>
                    <v-dialog v-model="dialog" max-width="500px">
                            
                        <template v-slot:activator="{ props }">
                            <div class="d-md-flex block justify-space-between w-100 pb-6 align-center">
                                <div class="d-flex align-center flex-fill border border-borderColor header-search rounded-pill px-5 ">
                                    <v-text-field v-model="search" variant="plain" density="compact"
                                        class="position-relative pt-0 ml-3 custom-placeholer-color" placeholder="Try to searching ..."
                                        single-line hide-details append-inner-icon="mdi-magnify">
                                    </v-text-field>
                                </div>
                                <v-btn color="primary" variant="flat" dark v-bind="props">Add New Item</v-btn>
                            </div>
                        </template>
                    </v-dialog>
                </v-toolbar>
            </template>
            <template v-slot:item.actions="{ item }">
                <div class="d-flex gap-2">

                    <EditIcon
                        height="20"
                        width="20"
                        class="text-primary cursor-pointer"
                        size="small"
                        @click=""
                    />
                    <TrashIcon
                        height="20"
                        width="20"
                        class="text-error cursor-pointer"
                        size="small"
                        @click=""
                    />
                </div>
            </template>
        </v-data-table>
    </v-card-text>
  </v-card>
  
</template>
