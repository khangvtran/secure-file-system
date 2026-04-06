import FileSystem from "./components/FileSystem/FileSystem";
import Login from "./components/Login/Login";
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

    if (!finishedAuthentication) return <div>Verifying authentication...</div>;
    if (!isAuthenticated) return <Login onLogin={onLogin} />;
    return <FileSystem></FileSystem>;

}
