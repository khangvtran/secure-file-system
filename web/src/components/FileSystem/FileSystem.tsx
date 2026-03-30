import "./FileSystem.css";
import {directoryEntries} from "./mock";
import {sortableTable} from "../SortableTable/SortableTable";
import {DirectoryEntry} from "./FileSystemType";
import {useMemo, useState} from "react";

export default function FileSystem() {

    // filter logic
    const [filterStr, setFilterStr] = useState('');
    const filterCol = 'name';

    const filteredEntries = useMemo(() => {
        if (!filterStr.trim()) {
            return directoryEntries;
        }

        return directoryEntries.filter((entry) =>
            entry.name.toLowerCase().includes(filterStr.toLowerCase())
        );
    }, [filterStr]);

    const { directoryEntry, requestSort, sortCfg } = sortableTable(filteredEntries);

    // support sorting
    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) {
            return "";
        }
        return sortCfg.key === name ? sortCfg.order : "";
    };

    return (
        <div>
            <input
                type="text"
                placeholder={`Filter table by ${filterCol}...`}
                value={filterStr}
                onChange={(e) => setFilterStr(e.target.value)}
            />

            <table className="file-table">
                <thead>
                <tr>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("name")}
                            className={getClassNamesFor("name") ?? ""}
                        >
                            Name
                        </button>
                    </th>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("type")}
                            className={getClassNamesFor("type") ?? ""}
                        >
                            Type
                        </button>
                    </th>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("size")}
                            className={getClassNamesFor("size") ?? ""}
                        >
                            Size
                        </button>
                    </th>
                </tr>
                </thead>

                <tbody>
                {directoryEntry.map((entry) => (
                    <tr key={entry.name}>
                        <td>{entry.name}</td>
                        <td>{entry.type}</td>
                        <td>{entry.size}</td>
                    </tr>
                ))}
                </tbody>
            </table>
        </div>
    );
}