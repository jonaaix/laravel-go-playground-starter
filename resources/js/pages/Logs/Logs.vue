<script setup>
import { computed, onMounted, ref, watch } from 'vue';
import {
    Button,
    Combobox,
    DataTable,
    IconButton,
    SearchInput,
    SortButton,
    useDataTable,
    useTranslator,
    useViewWidth,
} from '@cape-ui/cape-ui/vue';
import { formatDate } from '@shared/format.js';
import { PageHeader } from '@shell';
import IconArrowPath from './Components/IconArrowPath.vue';
import LogRow from './Components/LogRow.vue';
import { levelLabels } from './Support/levels.js';

const props = defineProps({
    dataUrl: { type: String, required: true },
    days: { type: Array, required: true },
    levels: { type: Array, required: true },
    perPageOptions: { type: Array, required: true },
    initial: { type: Object, required: true },
});

const COLUMN_COUNT = 5;

const { t } = useTranslator();
const { root, rootStyle } = useViewWidth();

const newestDay = props.days[0] ?? '';

const table = useDataTable(props.dataUrl, {
    defaults: { q: '', level: '', day: newestDay, sort: 'time', dir: 'desc', page: 1, perPage: props.perPageOptions[0] },
    initial: props.initial,
    filterKeys: ['level'],
});

const { state, rows, meta, loading, error, onSearchInput, clearSearch, setFilter, setSort, goToPage, setPerPage, reload, fetchData } = table;

const labels = levelLabels(t);
const levelOptions = props.levels.map((level) => ({ value: level, label: labels[level] }));
const dayOptions = computed(() => props.days.map((day) => ({ value: day, label: formatDate(`${day}T00:00:00`) })));

const openRow = ref(null);

watch(rows, () => (openRow.value = null));

function toggle(id) {
    openRow.value = openRow.value === id ? null : id;
}

function clearFilters() {
    state.q = '';
    state.level = '';
    reload({ resetPage: true });
}

onMounted(() => fetchData());
</script>

<template>
    <div ref="root" class="cape-view logs mx-auto w-full space-y-4" :style="rootStyle">
        <PageHeader :title="t('Logs')" />

        <DataTable
            shape="compact"
            :rows="rows"
            :meta="meta"
            :per-page="state.perPage"
            :per-page-options="props.perPageOptions"
            :col-count="COLUMN_COUNT"
            :loading="loading"
            :error="error"
            :error-message="t('Could not load the log')"
            floating-footer
            @retry="reload()"
            @page-change="goToPage"
            @per-page-change="setPerPage"
        >
            <template #toolbar>
                <SearchInput
                    :model-value="state.q"
                    :placeholder="t('Search logs')"
                    @update:model-value="onSearchInput"
                    @clear="clearSearch()"
                />
                <Combobox
                    variant="filter"
                    :model-value="state.level"
                    :options="levelOptions"
                    :placeholder="t('Level')"
                    :clear-option="false"
                    empty-value=""
                    @update:model-value="setFilter('level', $event)"
                />
                <div class="ml-auto flex items-center gap-2">
                    <Combobox
                        v-if="dayOptions.length > 0"
                        :model-value="state.day"
                        :options="dayOptions"
                        :clear-option="false"
                        :aria-label="t('Day')"
                        @update:model-value="setFilter('day', $event)"
                    />
                    <IconButton :label="t('Refresh')" size="lg" @click="reload()">
                        <IconArrowPath />
                    </IconButton>
                </div>
            </template>

            <template #head>
                <th class="w-10"><span class="sr-only">{{ t('Details') }}</span></th>
                <th class="w-28">
                    <SortButton field="time" :label="t('Time')" :sort="state.sort" :dir="state.dir" @sort="setSort" />
                </th>
                <th class="w-28">{{ t('Level') }}</th>
                <th>{{ t('Message') }}</th>
                <th>{{ t('Source') }}</th>
            </template>

            <LogRow
                v-for="row in rows"
                :key="row.id"
                :row="row"
                :open="openRow === row.id"
                :col-count="COLUMN_COUNT"
                @toggle="toggle(row.id)"
            />

            <template #empty>
                <div class="space-y-2 py-6 text-center text-sm text-cape-neutral-500 dark:text-cape-neutral-400">
                    <p>{{ state.q || state.level ? t('No matching entries') : t('No log entries yet') }}</p>
                    <Button v-if="state.q || state.level" variant="secondary" @click="clearFilters">
                        {{ t('Clear filters') }}
                    </Button>
                </div>
            </template>
        </DataTable>
    </div>
</template>
