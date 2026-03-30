import "./FileSystem.css";
import { directoryEntries } from "./mock";
import { sortableTable } from "../SortableTable/SortableTable";
import { DirectoryEntry } from "./FileSystemType";
import {useMemo, useState} from "react";

export default function FileSystem() {
    const { directoryEntry, requestSort, sortCfg } = sortableTable(directoryEntries);

    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) {
            return "";
        }
        return sortCfg.key === name ? sortCfg.order : "";
    };



    return (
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
    );
}