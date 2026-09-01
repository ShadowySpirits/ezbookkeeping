import { describe, expect, test } from 'vitest';

import { getTransactionTagGroupIds } from '@/lib/statistics.ts';
import { TransactionTag } from '@/models/transaction_tag.ts';

describe('getTransactionTagGroupIds', () => {
    const ungroupedTag = TransactionTag.createNewTag('Ungrouped', '0');
    ungroupedTag.id = 'tag-1';
    const groupedTag = TransactionTag.createNewTag('Grouped', 'group-1');
    groupedTag.id = 'tag-2';
    const secondGroupedTag = TransactionTag.createNewTag('Also grouped', 'group-1');
    secondGroupedTag.id = 'tag-3';
    const allTags = {
        [ungroupedTag.id]: ungroupedTag,
        [groupedTag.id]: groupedTag,
        [secondGroupedTag.id]: secondGroupedTag
    };

    test('does not treat a transaction without tags as part of the default group', () => {
        expect(getTransactionTagGroupIds([], allTags)).toEqual([]);
    });

    test('returns each real tag group once and ignores unknown tags', () => {
        expect(getTransactionTagGroupIds(['tag-1', 'tag-2', 'tag-3', 'unknown'], allTags)).toEqual(['0', 'group-1']);
    });
});
