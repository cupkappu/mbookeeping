'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { rateApi } from '@/lib/api';
import { normalizeCurrency, toDecimalNumber } from '@/lib/currency';

export interface ConversionItem {
  id: string;
  amount: number;
  currency: string;
}

interface ConvertedItem {
  converted: number;
  targetCurrency: string;
}

export function useCurrencyConversion(items: ConversionItem[], preferredCurrency: string) {
  const [convertedMap, setConvertedMap] = useState<Record<string, ConvertedItem>>({});
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  const target = normalizeCurrency(preferredCurrency);
  const stableItems = useMemo(
    () =>
      items
        .map((item) => ({
          ...item,
          amount: toDecimalNumber(item.amount),
        }))
        .filter((item) => Number.isFinite(item.amount)),
    [items]
  );

  const refresh = useCallback(async () => {
    if (stableItems.length === 0) {
      setConvertedMap({});
      setError(null);
      setLastUpdated(new Date());
      return;
    }

    const pairsMap = new Map<string, [string, string]>();
    stableItems.forEach((item) => {
      const source = normalizeCurrency(item.currency);
      if (source === target) {
        return;
      }
      pairsMap.set(`${source}_${target}`, [source, target]);
    });

    if (pairsMap.size === 0) {
      const sameCurrencyResults: Record<string, ConvertedItem> = {};
      stableItems.forEach((item) => {
        sameCurrencyResults[item.id] = {
          converted: item.amount,
          targetCurrency: target,
        };
      });
      setConvertedMap(sameCurrencyResults);
      setError(null);
      setLastUpdated(new Date());
      return;
    }

    setLoading(true);
    try {
      const batch = await rateApi.getRatesBatch(Array.from(pairsMap.values()));
      const rates = Array.isArray(batch?.rates) ? batch.rates : [];
      const rateMap = new Map<string, number>();
      rates.forEach((rate: { base: string; quote: string; value: number }) => {
        const key = `${normalizeCurrency(rate.base)}_${normalizeCurrency(rate.quote)}`;
        rateMap.set(key, Number(rate.value));
      });

      const nextMap: Record<string, ConvertedItem> = {};
      stableItems.forEach((item) => {
        const source = normalizeCurrency(item.currency);
        if (source === target) {
          nextMap[item.id] = { converted: item.amount, targetCurrency: target };
          return;
        }
        const rate = rateMap.get(`${source}_${target}`);
        if (rate !== undefined) {
          nextMap[item.id] = { converted: item.amount * rate, targetCurrency: target };
        }
      });

      setConvertedMap(nextMap);
      setError(null);
      setLastUpdated(new Date());
    } catch {
      setError('Failed to refresh exchange rates');
    } finally {
      setLoading(false);
    }
  }, [stableItems, target]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return {
    convertedMap,
    loading,
    error,
    lastUpdated,
    refresh,
  };
}
