<template>
  <div class="relative rounded-md border border-zinc-700 bg-zinc-950/70 overflow-hidden">
    <div
      ref="backdropRef"
      class="absolute inset-0 overflow-hidden pointer-events-none"
      aria-hidden="true"
    >
      <div class="min-h-full whitespace-pre-wrap break-words p-3 text-sm leading-5 text-zinc-200">
        <template v-if="displayValue">
          <template v-for="(segment, index) in segments" :key="`${index}-${segment.start}`">
            <span
              v-if="segment.kind === 'ref'"
              :class="segment.asset ? 'rounded bg-amber-200/35 px-0.5 text-zinc-50' : 'rounded bg-zinc-700/60 px-0.5 text-zinc-300'"
            >{{ segment.text }}</span>
            <span v-else>{{ segment.text }}</span>
          </template>
        </template>
      </div>
    </div>

    <textarea
      ref="textareaRef"
      :value="displayValue"
      :placeholder="placeholder"
      :disabled="disabled"
      class="relative z-10 block w-full resize-y border-0 bg-transparent p-3 text-sm leading-5 text-transparent caret-zinc-100 outline-none placeholder:text-zinc-500"
      :style="textareaStyle"
      @input="handleInput"
      @click="handlePointerSelection"
      @scroll="syncScroll"
      @mouseup="handlePointerSelection"
      @keyup="handlePointerSelection"
    />
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue';

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  minRows: {
    type: Number,
    default: 2,
  },
  maxRows: {
    type: Number,
    default: 6,
  },
  assetIndex: {
    type: Object,
    default: () => ({}),
  },
});

const emit = defineEmits(['update:modelValue', 'asset-click']);

const textareaRef = ref(null);
const backdropRef = ref(null);
const lineHeightPx = 20;
const verticalPaddingPx = 24;

const displayValue = computed(() => String(props.modelValue || ''));

function normalizeKey(value) {
  return String(value || '').trim().toLowerCase();
}

function buildSegments(value, assetIndex) {
  const text = String(value || '');
  const regex = /@([\p{L}\p{N}_-]+)/gu;
  const segments = [];
  let lastIndex = 0;
  for (const match of text.matchAll(regex)) {
    const start = match.index ?? 0;
    const token = match[1] || '';
    if (start > lastIndex) {
      segments.push({
        kind: 'text',
        text: text.slice(lastIndex, start),
        start: lastIndex,
        end: start,
      });
    }
    const rawText = match[0] || '';
    segments.push({
      kind: 'ref',
      text: rawText,
      token,
      asset: assetIndex[normalizeKey(token)] || null,
      start,
      end: start + rawText.length,
    });
    lastIndex = start + rawText.length;
  }
  if (lastIndex < text.length) {
    segments.push({
      kind: 'text',
      text: text.slice(lastIndex),
      start: lastIndex,
      end: text.length,
    });
  }
  return segments;
}

const segments = computed(() => buildSegments(displayValue.value, props.assetIndex || {}));

const textareaStyle = computed(() => {
  const minHeight = props.minRows * lineHeightPx + verticalPaddingPx;
  const maxHeight = props.maxRows * lineHeightPx + verticalPaddingPx;
  return {
    minHeight: `${minHeight}px`,
    maxHeight: `${maxHeight}px`,
  };
});

function resizeTextarea() {
  const el = textareaRef.value;
  if (!el) return;
  el.style.height = 'auto';
  const minHeight = props.minRows * lineHeightPx + verticalPaddingPx;
  const maxHeight = props.maxRows * lineHeightPx + verticalPaddingPx;
  const nextHeight = Math.max(minHeight, Math.min(el.scrollHeight, maxHeight));
  el.style.height = `${nextHeight}px`;
}

function syncScroll() {
  if (!textareaRef.value || !backdropRef.value) return;
  backdropRef.value.scrollTop = textareaRef.value.scrollTop;
  backdropRef.value.scrollLeft = textareaRef.value.scrollLeft;
}

function emitAssetAtCursor() {
  const el = textareaRef.value;
  if (!el) return;
  const cursor = Number(el.selectionStart || 0);
  const segment = segments.value.find((item) => item.kind === 'ref' && cursor >= item.start && cursor <= item.end);
  if (segment?.asset) {
    emit('asset-click', segment.asset);
  }
}

function handlePointerSelection() {
  emitAssetAtCursor();
}

function handleInput(event) {
  emit('update:modelValue', event?.target?.value || '');
}

watch(() => props.modelValue, async () => {
  await nextTick();
  resizeTextarea();
  syncScroll();
});

watch(() => props.minRows, resizeTextarea);
watch(() => props.maxRows, resizeTextarea);

onMounted(() => {
  resizeTextarea();
  syncScroll();
});
</script>
