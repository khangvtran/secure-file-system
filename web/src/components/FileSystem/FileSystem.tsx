import "./FileSystem.css";
import {directoryEntries} from "./mock";
import {sortableTable} from "../SortableTable/SortableTable";
import {DirectoryEntry} from "./FileSystemType";
import {useMemo, useState} from "react";

type Props = {
    logout: () => void;
    logoutError: string
};

export default function FileSystem({logout, logoutError}: Props) {
    // what user is currently typing
    // inputValue is a useState, it is set with every key stroke onChange of the filter input box
    const [inputValue, setInputValue] = useState("");

    // what is actually used to filter the table
    // appliedFilter is a useState, it is set onClick with the button
    const [appliedFilter, setAppliedFilter] = useState("");

    // filteredEntries is a useMemo, it returns the entire diredirectoryEntries if appliedFIlter is empty,
    // else it only returns those entries that include the string of appliedFilter
    const filteredEntries = useMemo(() => {
        if (!appliedFilter.trim()) {
            return directoryEntries;
        }

        return directoryEntries.filter((entry) =>
            entry.name.toLowerCase().includes(appliedFilter.toLowerCase())
        );
    }, [appliedFilter, directoryEntries]);

    const {directoryEntry, requestSort, sortCfg} = sortableTable(filteredEntries);

    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) {
            return "";
        }
        return sortCfg.key === name ? sortCfg.order : "";
    };

    const handleFilterSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        setAppliedFilter(inputValue);
    };

    return (
        <div>
            <form className="filter-row" onSubmit={handleFilterSubmit}>
                <input
                    type="text"
                    placeholder={`Filter table by name...`}
                    value={inputValue}
                    onChange={(e) => setInputValue(e.target.value)}
                />

                <button type="submit">
                    Filter
                </button>
            </form>

            <div className={"sorting-description"}>
                Toggle sorting ascending/descending by clicking on the field name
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

                {/*directoryEntry then is mapped into the row*/}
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
            <div>
                <button type="button" onClick={logout} className="logout-button">
                    Log out
                </button>
                {logoutError && <div>{logoutError}</div>}
            </div>
        </div>
    );
}