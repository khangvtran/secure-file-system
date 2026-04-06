import React, {useState} from "react";


type LoginRespOk = { username: string; message: string };
type LoginRespErr = { error?: string };

export default function Login() {
    const [username, setUsernname] = useState("")
    const [password, setPassword] = useState("")
    const [err, setErr] = useState("")

    async function submit(e: React.SubmitEvent<HTMLFormElement>){
        e.preventDefault()
        setErr("")
        try {
            const res = await fetch("/api/login", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                credentials: "include",
                body: JSON.stringify({ username, password }),
            })

            const data = await res.json()

            if (!res.ok) {
                if ("error" in data && data.error) {
                    setErr(data.error)
                } else {
                    setErr("Login failed")
                }
                return;
            }

        } catch {
            setErr("An error occurred while logging in. Please check the backend and try again.");
        }
    }

    return (
        <div>
            <h1>Login</h1>
            <form onSubmit={submit}>
                <div>
                    <label>Username</label>
                    <br/>
                    <input value={username}
                           onChange={(e) => setUsernname(e.target.value)}></input>
                </div>
                <div>
                    <label>Password</label>
                    <br/>
                    <input type="password"
                           value={password}
                           onChange={(e) => setPassword(e.target.value)}></input>
                </div>

                <button type="submit">Submit</button>

            </form>
        </div>
    )

}