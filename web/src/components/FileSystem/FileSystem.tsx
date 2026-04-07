import "./FileSystem.css";
import {sortableTable} from "../SortableTable/SortableTable";
import {DirectoryEntry} from "./FileSystemType";
import React, {useEffect, useMemo, useState} from "react";

type Props = {
    logout: () => void;
    logoutError: string
};

function joinPath(base: string, name: string): string {
    return base ? `${base}/${name}` : name
}

export default function FileSystem({logout, logoutError}: Props) {
    // what user is currently typing
    // inputValue is a useState, it is set with every keystroke onChange of the filter input box
    const [inputValue, setInputValue] = useState("");

    // what is actually used to filter the table
    // appliedFilter is a useState, it is set onClick with the button
    const [appliedFilter, setAppliedFilter] = useState("")

    const [currentPath, setCurrentPath] = useState("") // starting directory

    const [directoryEntries, setDirectoryEntries] = useState<DirectoryEntry[]>([])

    // set directory Content Error as a stateHook to enable the error message display
    // if there is issue with the directory fetching process
    const [dirContentErr, setDirContentErr] = useState("")

    useEffect( () => {
        async function getDirContents() {
            try {
                // URL encoding to handle directories whose names contain special character
                const encodedPath = currentPath
                    .split("/")
                    .filter((segment) => segment !== "")
                    .map((segment) => encodeURIComponent(segment))
                    .join("/")
                // if encodedPath was formed, use it as the directory path, else, use the root diredctory
                const url = encodedPath ? `/api/files/${encodedPath}` : "/api/files/";
                const response = await fetch(url, {
                        credentials: "include",
                    })
                if (!response.ok) {
                    const message = await response.text()
                    setDirContentErr(message || "Get directory content failed")
                    return
                }
                const data = await response.json()
                setDirectoryEntries(data["contents"]);
            } catch {
                setDirContentErr("get directory content failed, please check backend")
            }
        }
        getDirContents()
    }, [currentPath])

    // filteredEntries is a useMemo, it returns the entire diredirectoryEntries if appliedFIlter is empty,
    // else it only returns those entries that include the string of appliedFilter
    const filteredEntries = useMemo(() => {
        if (!appliedFilter.trim()) {
            return directoryEntries
        }

        return directoryEntries.filter((entry) =>
            entry.name.toLowerCase().includes(appliedFilter.toLowerCase())
        )
    }, [appliedFilter, directoryEntries])

    const {directoryEntry, requestSort, sortCfg} = sortableTable(filteredEntries);

    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) {
            return ""
        }
        return sortCfg.key === name ? sortCfg.order : ""
    }

    const handleFilterSubmit = (e: React.SubmitEvent<HTMLFormElement>) => {
        e.preventDefault()
        setAppliedFilter(inputValue)
    };

    const handleEntryClick = (entry: DirectoryEntry) => {
        if (entry.type !== "dir") {
            return;
        }

        //React will pass the current/old value of currentPath into that callback as prev.
        setCurrentPath((prev) => joinPath(prev, entry.name));    };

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

            {dirContentErr && <div>Error while getting directory content: {dirContentErr}</div>}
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
                            Size (bytes)
                        </button>
                    </th>
                </tr>
                </thead>

                <tbody>
                {directoryEntry.map((entry) => (
                    <tr key={entry.name}>
                        <td>
                            <button
                                type="button"
                                onClick={() => handleEntryClick(entry)}
                                disabled={entry.type !== "dir"}
                                className="name-button"
                            >
                                {entry.name}
                            </button>
                            {/*{dirContentErr && <div>dirContentErr</div>}*/}
                        </td>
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