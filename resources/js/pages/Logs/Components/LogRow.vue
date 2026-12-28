<script setup>
import { computed } from 'vue';
import { Badge, Icon, useTranslator } from '@cape-ui/cape-ui/vue';
import { formatDate, formatTime } from '@shared/format.js';
import { LEVEL_VARIANTS, levelLabels } from '../Support/levels.js';

const props = defineProps({
    row: { type: Object, required: true },
    open: { type: Boolean, required: true },
    colCount: { type: Number, required: true },
});

const emit = defineEmits(['toggle']);

const { t } = useTranslator();

const labels = levelLabels(t);
const detailsId = computed(() => `log-${props.row.id.replace(':', '-')}`);
</script>

<template>
    <tr
        class="cursor-pointer text-sm text-cape-neutral-700 transition-colors hover:bg-cape-neutral-50 dark:text-cape-neutral-300 dark:hover:bg-white/5"
        :class="open ? 'bg-cape-neutral-50 dark:bg-white/5' : ''"
        @click="emit('toggle')"
    >
        <td>
            <button
                type="button"
                class="grid size-6 place-items-center rounded-md text-cape-neutral-400 focus-visible:outline-2 focus-visible:outline-cape-primary-500 dark:text-cape-neutral-500"
                :aria-label="t('Details')"
                :aria-expanded="open"
                :aria-controls="detailsId"
                @click.stop="emit('toggle')"
            >
                <Icon name="cape:solid:chevron-right" class="size-4 transition-transform duration-200" :class="open ? 'rotate-90' : ''" />
            </button>
        </td>
        <td class="whitespace-nowrap tabular-nums text-cape-neutral-500 dark:text-cape-neutral-400">{{ formatTime(row.time) || '—' }}</td>
        <td>
            <Badge v-if="row.level" :variant="LEVEL_VARIANTS[row.level]">{{ labels[row.level] ?? row.level }}</Badge>
        </td>
        <td class="min-w-64 break-words font-medium text-cape-neutral-900 dark:text-white">{{ row.message }}</td>
        <td class="whitespace-nowrap">{{ row.source }}</td>
    </tr>
    <tr class="border-t-0" :class="open ? 'bg-cape-neutral-50 dark:bg-white/5' : ''">
        <td :id="detailsId" :colspan="colCount" class="!p-0">
            <div
                class="grid transition-[grid-template-rows] duration-350 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none"
                :class="open ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]'"
                :inert="!open"
            >
                <div class="min-h-0 overflow-hidden">
                    <div class="space-y-3 pb-4 pl-14 pr-4 text-sm">
                        <dl class="grid grid-cols-[max-content_minmax(0,1fr)] gap-x-6 gap-y-1">
                            <template v-if="row.time">
                                <dt class="text-cape-neutral-500 dark:text-cape-neutral-400">time</dt>
                                <dd class="tabular-nums text-cape-neutral-900 dark:text-white">{{ formatDate(row.time, { withTime: true }) }}</dd>
                            </template>
                            <template v-for="field in row.fields" :key="field.name">
                                <dt class="text-cape-neutral-500 dark:text-cape-neutral-400">{{ field.name }}</dt>
                                <dd class="whitespace-pre-wrap break-words text-cape-neutral-900 dark:text-white">{{ field.value }}</dd>
                            </template>
                        </dl>
                        <pre
                            v-if="row.stack"
                            class="max-h-96 overflow-auto rounded-lg bg-white p-3 font-mono text-xs leading-5 text-cape-neutral-700 ring-1 ring-cape-neutral-200 dark:bg-cape-neutral-950 dark:text-cape-neutral-300 dark:ring-white/10"
                        >{{ row.stack }}</pre>
                    </div>
                </div>
            </div>
        </td>
    </tr>
</template>
