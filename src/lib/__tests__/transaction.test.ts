import { describe, expect, test } from 'vitest';

import { hasTransactionListPageInHistory } from '@/lib/transaction.ts';

describe('hasTransactionListPageInHistory', () => {
    test('recognizes transaction list URLs with query parameters', () => {
        expect(hasTransactionListPageInHistory(['/', '/transaction/list?pageType=1'])).toBe(true);
    });

    test('does not match unrelated routes with the same prefix', () => {
        expect(hasTransactionListPageInHistory(['/', '/transaction/listing'])).toBe(false);
    });
});
