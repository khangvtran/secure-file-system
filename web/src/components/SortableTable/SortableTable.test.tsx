import { act, renderHook } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import { SortCfg, SortOrder, useSortableTable } from './SortableTable';

// Name asc (JS string compare: 'B'=66 < 'a'=97 < 'c'=99): Banana, apple, cherry
// Name desc: cherry, apple, Banana
// Size asc: Banana(50), cherry(100), apple(200)  ← differs from name order
// Size desc: apple(200), cherry(100), Banana(50)
const fixture = [
    { name: 'apple', type: 'file' as const, size: 200 },
    { name: 'Banana', type: 'dir' as const, size: 50 },
    { name: 'cherry', type: 'file' as const, size: 100 },
];

test('no sort key returns data in original order', () => {
    const setSortCfg = vi.fn();
    const { result } = renderHook(() =>
        useSortableTable(fixture, { key: null, order: 'asc' }, setSortCfg),
    );
    expect(result.current.directoryEntry.map((e) => e.name)).toEqual([
        'apple',
        'Banana',
        'cherry',
    ]);
});

test('empty data returns empty array without crash', () => {
    const setSortCfg = vi.fn();
    const { result } = renderHook(() =>
        useSortableTable([], { key: null, order: 'asc' }, setSortCfg),
    );
    expect(result.current.directoryEntry).toEqual([]);
});

test('requestSort calls setter with ascending for a new key', () => {
    const setSortCfg = vi.fn();
    const { result } = renderHook(() =>
        useSortableTable(fixture, { key: null, order: 'asc' }, setSortCfg),
    );

    act(() => result.current.requestSort('name'));

    expect(setSortCfg).toHaveBeenCalledWith({ key: 'name', order: 'asc' });
});

test('requestSort same key a second time calls setter with descending', () => {
    const setSortCfg = vi.fn();
    const { result, rerender } = renderHook(
        ({ sortCfg }: { sortCfg: SortCfg }) =>
            useSortableTable(fixture, sortCfg, setSortCfg),
        { initialProps: { sortCfg: { key: null, order: 'asc' as SortOrder } } },
    );

    act(() => result.current.requestSort('name'));
    rerender({ sortCfg: { key: 'name', order: 'asc' } });

    act(() => result.current.requestSort('name'));

    expect(setSortCfg).toHaveBeenLastCalledWith({ key: 'name', order: 'desc' });
});

test('requestSort on a different key resets direction to ascending', () => {
    const setSortCfg = vi.fn();
    const { result, rerender } = renderHook(
        ({ sortCfg }: { sortCfg: SortCfg }) =>
            useSortableTable(fixture, sortCfg, setSortCfg),
        { initialProps: { sortCfg: { key: null, order: 'asc' as SortOrder } } },
    );

    act(() => result.current.requestSort('name'));
    rerender({ sortCfg: { key: 'name', order: 'asc' } });

    act(() => result.current.requestSort('size'));

    expect(setSortCfg).toHaveBeenLastCalledWith({ key: 'size', order: 'asc' });
});

test('sorted output is correct when rerendered with a new sortCfg', () => {
    const setSortCfg = vi.fn();
    const { result, rerender } = renderHook(
        ({ sortCfg }: { sortCfg: SortCfg }) =>
            useSortableTable(fixture, sortCfg, setSortCfg),
        { initialProps: { sortCfg: { key: null, order: 'asc' as SortOrder } } },
    );

    rerender({ sortCfg: { key: 'name', order: 'asc' } });
    expect(result.current.directoryEntry.map((e) => e.name)).toEqual([
        'Banana',
        'apple',
        'cherry',
    ]);

    rerender({ sortCfg: { key: 'name', order: 'desc' } });
    expect(result.current.directoryEntry.map((e) => e.name)).toEqual([
        'cherry',
        'apple',
        'Banana',
    ]);

    rerender({ sortCfg: { key: 'size', order: 'asc' } });
    expect(result.current.directoryEntry.map((e) => e.name)).toEqual([
        'Banana',
        'cherry',
        'apple',
    ]);
});

test('rerender with new data re-applies the active sort', () => {
    const setSortCfg = vi.fn();
    const { result, rerender } = renderHook(
        ({ data, sortCfg }: { data: typeof fixture; sortCfg: SortCfg }) =>
            useSortableTable(data, sortCfg, setSortCfg),
        { initialProps: { data: fixture, sortCfg: { key: 'name', order: 'asc' as SortOrder } } },
    );

    // name asc on original fixture → Banana, apple, cherry
    expect(result.current.directoryEntry.map((e) => e.name)).toEqual([
        'Banana',
        'apple',
        'cherry',
    ]);

    const newData = [
        { name: 'zebra', type: 'file' as const, size: 10 },
        { name: 'mango', type: 'dir' as const, size: 20 },
    ];
    rerender({ data: newData, sortCfg: { key: 'name', order: 'asc' } });

    expect(result.current.directoryEntry.map((e) => e.name)).toEqual(['mango', 'zebra']);
});
