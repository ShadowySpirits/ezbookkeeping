import { beforeEach, describe, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({
    savedFilter: undefined as Record<string, boolean> | undefined,
    defaultTagFilter: {} as Record<string, boolean>,
    tags: [
        {
            id: 'tag-1',
            name: 'Tag 1',
            groupId: 'group-1',
            hidden: false
        },
        {
            id: 'tag-2',
            name: 'Tag 2',
            groupId: 'group-1',
            hidden: false
        }
    ]
}));

vi.mock('@/locales/helpers.ts', () => ({
    useI18n: () => ({ tt: (text: string) => text })
}));

vi.mock('@/stores/transactionTag.ts', () => ({
    useTransactionTagsStore: () => ({
        allTransactionTagsMap: {
            'tag-1': mocks.tags[0],
            'tag-2': mocks.tags[1]
        },
        allTransactionTagsByGroupMap: { 'group-1': mocks.tags },
        allTransactionTagGroups: [],
        allAvailableTagsCount: mocks.tags.length
    })
}));

vi.mock('@/stores/transaction.ts', () => ({
    useTransactionsStore: () => ({
        transactionsFilter: { tagFilter: '' },
        updateTransactionListFilter: vi.fn(),
        updateTransactionListInvalidState: vi.fn()
    })
}));

vi.mock('@/stores/statistics.ts', () => ({
    useStatisticsStore: () => ({
        transactionStatisticsFilter: { tagFilter: '' },
        updateTransactionStatisticsFilter: vi.fn(),
        updateTransactionStatisticsInvalidState: vi.fn()
    })
}));

vi.mock('@/stores/overview.ts', () => ({
    useOverviewStore: () => ({})
}));

vi.mock('@/stores/setting.ts', () => ({
    useSettingsStore: () => ({
        appSettings: { statistics: { defaultTagFilter: mocks.defaultTagFilter } },
        setStatisticsDefaultTagFilter: (value: Record<string, boolean>) => {
            mocks.savedFilter = value;
            mocks.defaultTagFilter = value;
        }
    })
}));

import { useTransactionTagFilterSettingPageBase } from '../TransactionTagFilterSettingPageBase.ts';
import type { TransactionTag } from '@/models/transaction_tag.ts';

describe('default transaction tag filter', () => {
    beforeEach(() => {
        mocks.savedFilter = undefined;
        mocks.defaultTagFilter = {};
    });

    test('saves and reloads a tag excluded with the checkbox model', () => {
        const page = useTransactionTagFilterSettingPageBase('statisticsDefault');
        page.loadFilterTagIds();
        page.updateTagSelected(mocks.tags[0]! as TransactionTag, false);
        page.saveFilterTagIds();

        const reloadedPage = useTransactionTagFilterSettingPageBase('statisticsDefault');
        reloadedPage.loadFilterTagIds();

        expect(mocks.savedFilter).toEqual({ 'tag-1': true });
        expect(reloadedPage.isTagChecked(mocks.tags[0]! as TransactionTag)).toBe(false);
        expect(reloadedPage.isTagChecked(mocks.tags[1]! as TransactionTag)).toBe(true);
    });

    test('supports selecting and clearing all visible tags in a group', () => {
        const page = useTransactionTagFilterSettingPageBase('statisticsDefault');
        page.loadFilterTagIds();

        page.selectNoneTags();
        page.saveFilterTagIds();
        expect(mocks.savedFilter).toEqual({ 'tag-1': true, 'tag-2': true });

        page.selectAllTags();
        page.saveFilterTagIds();
        expect(mocks.savedFilter).toEqual({});
    });
});
