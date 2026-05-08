import { DirectoryEntry } from "../FileSystem/FileSystemType";
import { useMemo } from "react";

export type SortOrder = "desc" | "asc";

export interface SortCfg {
    key: keyof DirectoryEntry | null;
    order: SortOrder;
}

export const useSortableTable = (
    data: DirectoryEntry[],
    sortCfg: SortCfg,
    setSortCfg: (cfg: SortCfg) => void,
) => {
    const sortedData = useMemo(() => {
        const sortableItems = [...data];

        if (sortCfg.key !== null) {
            sortableItems.sort((a, b) => {
                if (a[sortCfg.key!] < b[sortCfg.key!]) {
                    return sortCfg.order === "asc" ? -1 : 1;
                }
                if (a[sortCfg.key!] > b[sortCfg.key!]) {
                    return sortCfg.order === "asc" ? 1 : -1;
                }
                return 0;
            });
        }

        return sortableItems;
    }, [data, sortCfg]);

    const requestSort = (key: keyof DirectoryEntry) => {
        let order: SortOrder = "asc";

        if (sortCfg.key === key && sortCfg.order === "asc") {
            order = "desc";
        }

        setSortCfg({ key, order });
    };

    return { directoryEntry: sortedData, requestSort, sortCfg };
};
