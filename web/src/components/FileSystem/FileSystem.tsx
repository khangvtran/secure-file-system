import "./FileSystem.css";
import { SortCfg, SortOrder, useSortableTable } from "../SortableTable/SortableTable";
import { DirectoryEntry } from "./FileSystemType";
import React, { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";

type Props = {
    logout: () => void;
    logoutError: string
};

function joinPath(base: string, name: string): string {
    return base ? `${base}/${name}` : name
}

function encodePath(path: string): string {
    return path
        .split("/")
        .filter((s) => s !== "")
        .map((s) => encodeURIComponent(s))
        .join("/");
}

export default function FileSystem({logout, logoutError}: Props) {
    const navigate = useNavigate();
    const { '*': rawPath } = useParams();
    const currentPath = rawPath ?? "";

    const [searchParams, setSearchParams] = useSearchParams();
    const appliedFilter = searchParams.get("filter")  ?? "";
    const sortKey       = (searchParams.get("sort")   ?? null) as keyof DirectoryEntry | null;
    const sortOrder     = (searchParams.get("order")  ?? "asc") as SortOrder;
    const sortCfg: SortCfg = { key: sortKey, order: sortOrder };

    const breadcrumbs = useMemo(() => {
        const segments = currentPath.split("/").filter((s) => s !== "");
        const crumbs: { label: string; path: string }[] = [{ label: "root", path: "" }];
        let acc = "";
        for (const seg of segments) {
            acc = acc ? `${acc}/${seg}` : seg;
            crumbs.push({ label: seg, path: acc });
        }
        return crumbs;
    }, [currentPath]);

    const [inputValue, setInputValue] = useState(appliedFilter);
    useEffect(() => { setInputValue(appliedFilter); }, [appliedFilter]);

    const [directoryEntries, setDirectoryEntries] = useState<DirectoryEntry[]>([])
    const [dirContentErr, setDirContentErr] = useState("")

    function updateFilterSort(filter: string, sort: keyof DirectoryEntry | null, order: SortOrder) {
        const params = new URLSearchParams();
        if (filter) params.set("filter", filter);
        if (sort)   params.set("sort",   sort);
        if (order !== "asc") params.set("order", order);
        setSearchParams(params, { replace: true });
    }

    useEffect(() => {
        const controller = new AbortController();
        async function getDirContents() {
            try {
                const url = currentPath ? `/api/files/${encodePath(currentPath)}` : "/api/files/";
                const response = await fetch(url, { credentials: "include", signal: controller.signal })
                if (!response.ok) {
                    const message = await response.text()
                    setDirContentErr(message || "Get directory content failed")
                    return
                }
                const data = await response.json()
                setDirectoryEntries(data["contents"]);
                setDirContentErr("");
            } catch (e) {
                if (e instanceof DOMException && e.name === "AbortError") return;
                setDirContentErr("get directory content failed, please check backend")
            }
        }
        getDirContents()
        return () => controller.abort();
    }, [currentPath])

    const filteredEntries = useMemo(() => {
        if (!appliedFilter.trim()) {
            return directoryEntries
        }
        return directoryEntries.filter((entry) =>
            entry.name.toLowerCase().includes(appliedFilter.toLowerCase())
        )
    }, [appliedFilter, directoryEntries])

    const { directoryEntry, requestSort } = useSortableTable(
        filteredEntries,
        sortCfg,
        (cfg) => updateFilterSort(appliedFilter, cfg.key, cfg.order),
    );

    const getClassNamesFor = (name: keyof DirectoryEntry): string => {
        if (!sortCfg.key) return ""
        return sortCfg.key === name ? sortCfg.order : ""
    }

    const handleFilterSubmit = (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault()
        updateFilterSort(inputValue, sortCfg.key, sortCfg.order);
    };

    const handleEntryClick = (entry: DirectoryEntry) => {
        if (entry.type !== "dir") return;
        setInputValue("");
        navigate(`/files/${encodePath(joinPath(currentPath, entry.name))}`);
    };

    return (
        <div>
            <nav className="breadcrumbs">
                {breadcrumbs.map((crumb, i) => {
                    const isLast = i === breadcrumbs.length - 1;
                    return (
                        <span key={i}>
                            {i > 0 && <span className="breadcrumb-separator"> / </span>}
                            {isLast ? (
                                <span className="breadcrumb-current">{crumb.label}</span>
                            ) : (
                                <Link to={`/files/${encodePath(crumb.path)}`} className="breadcrumb-link">
                                    {crumb.label}
                                </Link>
                            )}
                        </span>
                    );
                })}
            </nav>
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
