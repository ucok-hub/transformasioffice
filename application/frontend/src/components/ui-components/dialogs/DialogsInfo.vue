<script setup lang="ts">
import { ref } from "vue";
import { useSistemstore } from "@/stores/sistemStore";
import { CheckIcon } from "vue-tabler-icons";

const storeSistem = useSistemstore();

const dialog = ref(false);
const funDialog = (val:string) => {
  storeSistem.isDialog = false
  storeSistem.valDialog = val
}
</script>

<template>
  <div class="text-center">
    <v-dialog v-model="storeSistem.isDialog" persistent max-width="600">
      <v-card v-for="dialog in storeSistem.dtDialog"
      >
        <v-card-item class="text-center mt-4">
          <v-avatar size="90" color="primary" v-if="dialog.icon == 'check'" >
            <CheckIcon stroke-width="2" class="text-white" style="width: 80%; height: 80%;"/>
          </v-avatar>
          <v-avatar size="90" color="error" v-if="dialog.icon == 'x'" >
            <XIcon stroke-width="2" class="text-white" style="width: 80%; height: 80%;" />
          </v-avatar>
          
        </v-card-item>
        <v-card-item class="text-center">
            <div class="text-h6 font-weight-semibold text-decoration-none color-inherit">{{ dialog.title }}</div>
            <div class="text-subtitle-1 text-grey100 mt-2 mb-4">{{ dialog.subtitle }}</div>

        </v-card-item>
        <v-card-item class="text-center">
          <div class="mb-2">
            <v-btn v-if="dialog.buttonYes == true" size="large" color="primary" rounded="pill" 
              @click="funDialog((dialog.buttonYesVal)?dialog.buttonYesVal:'')" >
              {{ dialog.buttonYesText }}
            </v-btn>
            <v-btn v-if="dialog.buttonNo == true" size="large" class="ml-4" 
              @click="funDialog((dialog.buttonNoVal)?dialog.buttonNoVal:'')" color="error" rounded="pill">
              {{ dialog.buttonNoText }}
            </v-btn>
          </div>
        </v-card-item>
      </v-card>
    </v-dialog>
  </div>
</template>
