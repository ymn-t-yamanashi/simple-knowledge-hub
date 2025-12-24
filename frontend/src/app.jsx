import React, { useState, useEffect } from 'react';
import { createRoot } from 'react-dom/client';

const API = "http://localhost:8080/api";

const App = () => {
    const [auth, setAuth] = useState({ token: localStorage.getItem("t"), id: localStorage.getItem("u") });
    const [view, setView] = useState("login");
    const [articles, setArticles] = useState([]);
    const [form, setForm] = useState({ email: "", password: "", title: "", content: "" });
    const [error, setError] = useState("");

    const fetchAll = async () => {
        const r = await fetch(`${API}/articles`);
        setArticles(await r.json());
    };

    useEffect(() => { fetchAll(); }, []);

    const handleAuth = async (e) => {
        e.preventDefault();
        const r = await fetch(`${API}/${view}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email: form.email, password: form.password })
        });
        const data = await r.json();
        if (!r.ok) return setError(data.error);

        if (view === "login") {
            localStorage.setItem("t", data.token);
            localStorage.setItem("u", data.user_id);
            setAuth({ token: data.token, id: data.user_id });
        } else {
            setView("login");
            alert("登録完了、ログインしてください");
        }
    };

    const submitPost = async () => {
        await fetch(`${API}/articles`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${auth.token}`, 'Content-Type': 'application/json' },
            body: JSON.stringify({ title: form.title, content: form.content })
        });
        fetchAll();
    };

    if (!auth.token) return (
        <div style={{padding: "20px"}}>
            <h2>Knowledge Hub - {view.toUpperCase()}</h2>
            {error && <p style={{color: "red"}}>{error}</p>}
            <form onSubmit={handleAuth}>
                <input placeholder="Email" onChange={e => setForm({...form, email: e.target.value})} /><br/>
                <input type="password" placeholder="Pass" onChange={e => setForm({...form, password: e.target.value})} /><br/>
                <button type="submit">{view === "login" ? "Login" : "Sign Up"}</button>
            </form>
            <button onClick={() => setView(view === "login" ? "register" : "login")}>
                {view === "login" ? "新規登録へ" : "ログインへ"}
            </button>
        </div>
    );

    return (
        <div style={{padding: "20px"}}>
            <h1>Simple Knowledge Hub <button onClick={() => {localStorage.clear(); location.reload();}}>Logout</button></h1>
            <div style={{background: "#f0f0f0", padding: "10px"}}>
                <input placeholder="タイトル" onChange={e => setForm({...form, title: e.target.value})} /><br/>
                <textarea placeholder="内容" onChange={e => setForm({...form, content: e.target.value})} /><br/>
                <button onClick={submitPost}>投稿する</button>
            </div>
            <hr />
            {articles.map(a => (
                <div key={a.ID} style={{borderBottom: "1px solid #ddd"}}>
                    <h3>{a.title} <small>by {a.user?.email}</small></h3>
                    <p>{a.content}</p>
                    {a.user_id == auth.id && (
                        <button onClick={async () => {
                            await fetch(`${API}/articles/${a.ID}`, {
                                method: 'DELETE',
                                headers: { 'Authorization': `Bearer ${auth.token}` }
                            });
                            fetchAll();
                        }}>削除</button>
                    )}
                </div>
            ))}
        </div>
    );
};

createRoot(document.getElementById('root')).render(<App />);