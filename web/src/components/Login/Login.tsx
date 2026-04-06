import React, {useState} from "react";
import "./Login.css"

type Props = {
    onLogin: () => void;
};

export default function Login({onLogin}: Props) {
    const [username, setUsernname] = useState("")
    const [password, setPassword] = useState("")
    const [err, setErr] = useState("")

    async function submit(e: React.SubmitEvent<HTMLFormElement>) {
        e.preventDefault()
        setErr("")
        try {
            const res = await fetch("/api/login", {
                method: "POST",
                headers: {"Content-Type": "application/json"},
                credentials: "include",
                body: JSON.stringify({username, password}),
            })
            if (!res.ok) {
                const message = await res.text();
                setErr(message || "Login failed");
                return;
            }
            onLogin()

        } catch {
            setErr("An error occurred while logging in. Please check the backend and try again.");
        }
    }

    return (
        <div className="login-page">
            <div className="login-box">
                <h1 className="login-title">Login to File System</h1>
                {err && <div className="login-error">{err}</div>}
                <form className="login-form" onSubmit={submit}>
                    <div className="form-group">
                        <label>Username</label>
                        <input
                            value={username}
                            onChange={(e) => setUsernname(e.target.value)}
                        />
                    </div>
                    <div className="form-group password-group">
                        <label>Password</label>
                        <input
                            type="password"
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                        />
                    </div>
                    <button type="submit">Submit</button>
                </form>
            </div>
        </div>
    );

}