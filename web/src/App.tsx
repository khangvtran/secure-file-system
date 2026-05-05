import FileSystem from "./components/FileSystem/FileSystem";
import Login from "./components/Login/Login";
import { Navigate, Route, Routes } from "react-router";
import {useEffect, useState} from "react";

export function App() {
    /*this implementation uses two state hook: isAuthenticated and finishedAuthentication
    isAuthenticated: default as false, flip to true after login successfully
    finishedAuthentication: functions as a gatekeeper to prevent react to render the login page again when the page loads
    Explanation: without finishedAuthentication, when the page loads, all state is reset to default, react renders <Login>
                 useEffect kicks in and finishes authentication, and renders the <FileSystem>
                   with finishedAuthentication as the required final steps of checkSession useEffect, react will wait til the code execute  setFinishedAuthentication(true)
     */
    const [isAuthenticated, setIsAuthenticated] = useState(false)
    const [finishedAuthentication, setFinishedAuthentication] = useState(false)
    const [logoutErr, setLogOutErr] = useState("")

    useEffect( () => {
        async function checkSession() {
            try {
                const res = await fetch("/api/session", {
                    method: "GET",
                    credentials: "include",
                })
                setIsAuthenticated(res.ok)
            } catch {
                setIsAuthenticated(false);
            } finally {
                setFinishedAuthentication(true)
            }
        }

        checkSession()
    }, [])

    function onLogin() {
        setIsAuthenticated(true)
    }

    async function onLogout() {
        try{
            // call the logout api, unset cookie and clear out the
            const res = await fetch("/api/logout", {
                method: "POST",
                credentials: "include",
            })
            if (!res.ok) {
                const message = await res.text();
                setLogOutErr(message || "Logout failed");
                return;
            }
            // flip the isAuthenticated state, effectively leads to the logout to landing page (login page in the UI)
            setIsAuthenticated(false)
        } catch {
            setLogOutErr("An error occurred while logging out. Please check the backend and try again.")
        }

    }

    if (!finishedAuthentication) return <div>Verifying authentication...</div>
    if (!isAuthenticated) return <Login onLogin={onLogin} />
    return (
        <Routes>
            <Route path="/files/*" element={<FileSystem logout={onLogout} logoutError={logoutErr} />} />
            <Route path="*" element={<Navigate to="/files/" replace />} />
        </Routes>
    );

}
