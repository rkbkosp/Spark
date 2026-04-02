<template>
  <div ref="containerRef" class="min-h-0 overflow-auto" @scroll="handleScroll">
    <template v-if="virtualizationEnabled">
      <div :style="{ height: `${totalHeight}px`, position: 'relative' }">
        <div :style="{ transform: `translateY(${offsetY}px)` }">
          <div
            v-for="(item, index) in visibleItems"
            :key="itemKey(item, startIndex + index)"
            :style="{ height: `${itemHeight}px` }"
          >
            <slot :item="item" :index="startIndex + index" />
          </div>
        </div>
      </div>
    </template>
    <template v-else>
      <div v-for="(item, index) in items" :key="itemKey(item, index)">
        <slot :item="item" :index="index" />
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

const props = defineProps({
  items: {
    type: Array,
    default: () => [],
  },
  itemHeight: {
    type: Number,
    required: true,
  },
  overscan: {
    type: Number,
    default: 4,
  },
  threshold: {
    type: Number,
    default: 40,
  },
  keyField: {
    type: String,
    default: 'id',
  },
});

const containerRef = ref(null);
const viewportHeight = ref(0);
const scrollTop = ref(0);

const virtualizationEnabled = computed(() => props.items.length > props.threshold);
const startIndex = computed(() => {
  if (!virtualizationEnabled.value) return 0;
  return Math.max(0, Math.floor(scrollTop.value / props.itemHeight) - props.overscan);
});
const visibleCount = computed(() => {
  if (!virtualizationEnabled.value) return props.items.length;
  return Math.ceil(viewportHeight.value / props.itemHeight) + props.overscan * 2;
});
const endIndex = computed(() => Math.min(props.items.length, startIndex.value + visibleCount.value));
const visibleItems = computed(() => props.items.slice(startIndex.value, endIndex.value));
const totalHeight = computed(() => props.items.length * props.itemHeight);
const offsetY = computed(() => startIndex.value * props.itemHeight);

function measure() {
  viewportHeight.value = containerRef.value?.clientHeight || 0;
}

function handleScroll(event) {
  scrollTop.value = event.target.scrollTop || 0;
}

function itemKey(item, index) {
  return item?.[props.keyField] ?? index;
}

onMounted(() => {
  measure();
  window.addEventListener('resize', measure);
});

onBeforeUnmount(() => {
  window.removeEventListener('resize', measure);
});
</script>
