<script setup lang="ts">
  import { encodeModelBarcode } from "~/lib/templates/model-barcode";

  const props = defineProps<{ reference: string; detail?: boolean }>();
  const barcode = computed(() => encodeModelBarcode(props.reference));
  const height = computed(() => (props.detail ? 48 : 30));
</script>

<template>
  <div v-if="barcode" class="max-w-full overflow-x-auto" :class="detail ? 'w-fit' : 'min-w-0'">
    <svg
      xmlns="http://www.w3.org/2000/svg"
      class="block bg-white"
      role="img"
      :aria-label="`Code Barre : ${reference}`"
      :viewBox="`0 0 ${barcode.width} ${height}`"
      :width="barcode.width * 2"
      :height="height"
      preserveAspectRatio="none"
      shape-rendering="crispEdges"
    >
      <rect
        v-for="bar in barcode.bars"
        :key="bar.x"
        :x="bar.x"
        y="2"
        :width="bar.width"
        :height="height - 4"
        fill="black"
      />
    </svg>
    <p v-if="detail" class="mt-1 break-all text-center text-xs">{{ reference }}</p>
  </div>
  <span v-else-if="detail" class="text-muted-foreground">Code-barres indisponible pour cette référence.</span>
</template>
