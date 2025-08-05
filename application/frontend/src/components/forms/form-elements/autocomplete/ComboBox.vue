<script setup lang="ts">
import { computed } from 'vue';

// ✅ Definisikan props
const props = defineProps<{
  modelValue: string[]; // Untuk v-model
  items: string[];
  id?: string;
  color?: string;
  variant?: string;
  density?: string;
}>();

// ✅ Emit untuk update v-model
const emit = defineEmits<{
  (e: 'update:modelValue', value: string[]): void;
}>();

// ✅ Binding ke v-model
const value = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});
</script>

<template>
  <v-autocomplete
    v-model="value"
    :id="id"
    :items="items"
    :color="color"
    :variant="variant"
    :density="density"
    hide-details
  />
</template>
