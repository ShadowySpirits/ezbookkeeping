import { describe, expect, test, vi } from 'vitest';

vi.mock('@/stores/setting.ts', () => ({
    useSettingsStore: vi.fn()
}));

import {
    ALL_ALLOWED_CLOUD_SYNC_APP_SETTING_KEY_TYPES,
    UserApplicationCloudSettingType
} from '@/core/setting.ts';
import { ALL_APPLICATION_CLOUD_SETTINGS } from '../AppCloudSyncPageBase.ts';

describe('application cloud sync settings', () => {
    test('exposes every supported cloud setting in the settings list', () => {
        const displayedSettingKeys = new Set<string>();

        for (const category of ALL_APPLICATION_CLOUD_SETTINGS) {
            for (const item of category.items) {
                displayedSettingKeys.add(item.settingKey);

                for (const relatedSettingKey of item.relatedSettingKeys ?? []) {
                    displayedSettingKeys.add(relatedSettingKey);
                }
            }
        }

        expect([...displayedSettingKeys].sort()).toEqual(Object.keys(ALL_ALLOWED_CLOUD_SYNC_APP_SETTING_KEY_TYPES).sort());
    });

    test('syncs the default tag filter as a boolean map', () => {
        expect(ALL_ALLOWED_CLOUD_SYNC_APP_SETTING_KEY_TYPES['statistics.defaultTagFilter'])
            .toBe(UserApplicationCloudSettingType.StringBooleanMap);
    });
});
