export const LEVEL_VARIANTS = { error: 'danger', warning: 'warning', info: 'neutral', debug: 'neutral' };

export function levelLabels(t) {
    return { error: t('Error'), warning: t('Warning'), info: t('Info'), debug: t('Debug') };
}
