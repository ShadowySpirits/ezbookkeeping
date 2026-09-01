import { describe, expect, test } from 'vitest';

import { ChartDataType, StatisticsAnalysisType } from '@/core/statistics.ts';

describe('tag-based chart data types', () => {
    test.each([
        ChartDataType.ExpenseByTagGroup,
        ChartDataType.IncomeByTagGroup,
        ChartDataType.ExpenseByTag,
        ChartDataType.IncomeByTag
    ])('$name is only available for categorical analysis', chartDataType => {
        expect(chartDataType.isAvailableAnalysisType(StatisticsAnalysisType.CategoricalAnalysis)).toBe(true);
        expect(chartDataType.isAvailableAnalysisType(StatisticsAnalysisType.TrendAnalysis)).toBe(false);
        expect(chartDataType.isAvailableAnalysisType(StatisticsAnalysisType.AssetTrends)).toBe(false);
    });
});

describe('chart data type identifiers', () => {
    test.each([
        ChartDataType.ExpenseByTagGroup,
        ChartDataType.IncomeByTagGroup,
        ChartDataType.ExpenseByTag,
        ChartDataType.IncomeByTag,
        ChartDataType.TotalAssetsByCurrency,
        ChartDataType.TotalLiabilitiesByCurrency
    ])('$name resolves to its own chart type', chartDataType => {
        expect(ChartDataType.valueOf(chartDataType.type)).toBe(chartDataType);
    });
});
