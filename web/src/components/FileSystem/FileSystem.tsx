import "./FileSystem.css";
import {directoryEntries} from "./mock";
import {sortableTable} from "../SortableTable/SortableTable";
import {DirectoryEntry} from "./FileSystemType";
import {useMemo, useState} from "react";

export default function FileSystem() {
    // what user is currently typing
    const [inputValue, setInputValue] = useState("");

    // what is actually used to filter the table
    const [appliedFilter, setAppliedFilter] = useState("");

    const filterCol = "name";

    const filteredEntries = useMemo(() => {
        if (!appliedFilter.trim()) {
            return directoryEntries;
        }

        return directoryEntries.filter((entry) =>
            entry.name.toLowerCase().includes(appliedFilter.toLowerCase())
        );
    }, [appliedFilter]);

    const {directoryEntry, requestSort, sortCfg} = sortableTable(filteredEntries);

    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) {
            return "";
        }
        return sortCfg.key === name ? sortCfg.order : "";
    };

    const handleFilter = () => {
        setAppliedFilter(inputValue);
    };

    return (
        <div>
            <div className="filter-row">
            <input
                type="text"
                placeholder={`Filter table by ${filterCol}...`}
                value={inputValue}
                onChange={(e) => setInputValue(e.target.value)}
            />

            <button type="button" onClick={handleFilter}>
                Filter
            </button>
            </div>

            <table className="file-table">
                <thead>
                <tr>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("name")}
                            className={getClassNamesFor("name")}
                        >
                            Name
                        </button>
                    </th>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("type")}
                            className={getClassNamesFor("type")}
                        >
                            Type
                        </button>
                    </th>
                    <th>
                        <button
                            type="button"
                            onClick={() => requestSort("size")}
                            className={getClassNamesFor("size")}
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