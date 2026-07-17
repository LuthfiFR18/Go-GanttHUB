import { Gantt, Willow } from "@svar-ui/react-gantt";
import "@svar-ui/react-gantt/all.css";
import { type FormEvent, type PointerEvent as ReactPointerEvent, useEffect, useRef, useState } from "react";

type Project = {
  id: string;
  name: string;
};
type AuthSession = { token: string; user: { email: string; role: "admin" | "editor" | "viewer" } };

type GanttTask = {
  id: string;
  text: string;
  start: string;
  end: string;
  progress: number;
  type: "task" | "summary";
  priority: string;
  open?: boolean;
};

type GanttResponse = {
  tasks: GanttTask[];
};

type TaskForm = {
  text: string;
  start: string;
  end: string;
  isParent: boolean;
  priority: string;
};

type GanttAPI = {
  exec(action: "scroll-chart", data: { left: number }): unknown;
  getState(): { scrollLeft: number };
};

const emptyTaskForm: TaskForm = { text: "", start: "", end: "", isParent: false, priority: "Medium" };

const ganttColumns = [
  { id: "text", header: "Task", flexgrow: 2, sort: true },
  { id: "start", header: "Start date", flexgrow: 1, align: "center" as const, sort: true },
  { id: "end", header: "End date", flexgrow: 1, align: "center" as const, sort: true }
];

function dateForInput(value: string) {
  return value.slice(0, 10);
}

function App() {
  const [auth, setAuth] = useState<AuthSession | null>(() => {
    const saved = localStorage.getItem("go-gantt-auth");
    try { return saved ? JSON.parse(saved) as AuthSession : null; } catch { return null; }
  });
  const [projects, setProjects] = useState<Project[]>([]);
  const [projectID, setProjectID] = useState("");
  const [data, setData] = useState<GanttResponse>({ tasks: [] });
  const [filterStartDate, setFilterStartDate] = useState("");
  const [filterEndDate, setFilterEndDate] = useState("");
  const [error, setError] = useState("");
  const [selectedTaskID, setSelectedTaskID] = useState("");
  const [taskForm, setTaskForm] = useState<TaskForm>(emptyTaskForm);
  const [isSaving, setIsSaving] = useState(false);
  const [isEditorOpen, setIsEditorOpen] = useState(false);
  const [editorMode, setEditorMode] = useState<"edit" | "create-task" | "create-child">("edit");
  const [parentTaskTitle, setParentTaskTitle] = useState("");
  const [coverURL, setCoverURL] = useState("");
  const [isUploadingCover, setIsUploadingCover] = useState(false);
  const [showRegister, setShowRegister] = useState(false);
  const taskListRef = useRef<GanttTask[]>([]);
  const ganttAPIRef = useRef<GanttAPI | null>(null);
  const panStateRef = useRef<{ pointerID: number; startX: number; startScrollLeft: number } | null>(null);
  taskListRef.current = data.tasks;

  useEffect(() => {
    if (auth) void loadProjects();
  }, [auth]);

  useEffect(() => {
    if (projectID) {
      void loadGantt(projectID);
	  loadProjectCover(projectID);
    }
  }, [projectID]);

  async function loadProjects() {
    try {
      const response = await apiFetch("/api/projects");
      if (!response.ok) throw new Error("Gagal mengambil daftar project.");
      const result = (await response.json()) as Project[];
      setProjects(result);
      setProjectID(result[0]?.id ?? "");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Terjadi kesalahan.");
    }
  }

  async function loadGantt(id: string) {
    try {
      setError("");
      const response = await apiFetch(`/api/projects/${encodeURIComponent(id)}/gantt`);
      if (!response.ok) throw new Error("Gagal mengambil data Gantt.");
      setData((await response.json()) as GanttResponse);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Terjadi kesalahan.");
    }
  }

  function loadProjectCover(id: string) {
    setCoverURL(`/api/projects/${encodeURIComponent(id)}/cover`);
  }

  async function uploadProjectCover(file: File) {
    if (!projectID) return;
    if (!file.type.startsWith("image/")) {
      setError("File cover harus berupa gambar.");
      return;
    }

    try {
      setError("");
      setIsUploadingCover(true);
      const formData = new FormData();
      formData.append("image", file);
      const response = await apiFetch(`/api/projects/${encodeURIComponent(projectID)}/cover`, {
        method: "PUT",
        body: formData
      });
      if (!response.ok) throw new Error("Gagal mengunggah cover project.");
      setCoverURL(`/api/projects/${encodeURIComponent(projectID)}/cover?v=${Date.now()}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Terjadi kesalahan.");
    } finally {
      setIsUploadingCover(false);
    }
  }

  function openTaskEditor(taskID: string) {
    setSelectedTaskID(taskID);
    const task = taskListRef.current.find((item) => item.id === taskID);
    setTaskForm(task
      ? {
        text: task.text,
        start: dateForInput(task.start),
        end: dateForInput(task.end),
        isParent: task.type === "summary",
        priority: task.priority || "Medium"
      }
      : emptyTaskForm);
    setEditorMode("edit");
    setParentTaskTitle(task?.text ?? "");
    setIsEditorOpen(Boolean(task));
  }

  function openCreateChildEditor() {
    setTaskForm(emptyTaskForm);
    setEditorMode("create-child");
  }

  function openCreateTaskEditor() {
    setSelectedTaskID("");
    setTaskForm(emptyTaskForm);
    setParentTaskTitle("");
    setCoverURL("");
    setEditorMode("create-task");
    setIsEditorOpen(true);
  }

  function closeTaskEditor() {
    if (isSaving) return;
    setIsEditorOpen(false);
  }

  function changeProject(id: string) {
    setProjectID(id);
    setSelectedTaskID("");
    setTaskForm(emptyTaskForm);
    setIsEditorOpen(false);
    setEditorMode("edit");
    setParentTaskTitle("");
    setFilterStartDate("");
    setFilterEndDate("");
  }

  function startChartPan(event: ReactPointerEvent<HTMLDivElement>) {
    if (event.button !== 0 || !(event.target instanceof Element) || event.target.closest(".wx-bar, .wx-grid")) return;

    const api = ganttAPIRef.current;
    if (!api) return;

    panStateRef.current = {
      pointerID: event.pointerId,
      startX: event.clientX,
      startScrollLeft: api.getState().scrollLeft
    };
    event.currentTarget.setPointerCapture(event.pointerId);
    event.currentTarget.classList.add("is-panning");
  }

  function moveChartPan(event: ReactPointerEvent<HTMLDivElement>) {
    const panState = panStateRef.current;
    if (!panState || panState.pointerID !== event.pointerId) return;

    ganttAPIRef.current?.exec("scroll-chart", {
      left: Math.max(0, panState.startScrollLeft - (event.clientX - panState.startX))
    });
  }

  function stopChartPan(event: ReactPointerEvent<HTMLDivElement>) {
    if (panStateRef.current?.pointerID !== event.pointerId) return;
    panStateRef.current = null;
    event.currentTarget.classList.remove("is-panning");
    if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
  }

  async function saveTask(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (editorMode === "edit" && !selectedTaskID) return;

    if (!taskForm.text.trim() || !taskForm.start || !taskForm.end) {
      setError("Title, start date, dan end date wajib diisi.");
      return;
    }
    if (taskForm.end < taskForm.start) {
      setError("End date tidak boleh lebih awal dari start date.");
      return;
    }

    try {
      setError("");
      setIsSaving(true);
      const isCreating = editorMode !== "edit";
      const isCreatingChild = editorMode === "create-child";
      const response = await apiFetch(isCreating
        ? "/api/tasks"
        : `/api/tasks/${encodeURIComponent(selectedTaskID)}`, {
        method: isCreating ? "POST" : "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(isCreating
          ? {
            project: projectID,
            ...(isCreatingChild ? { parent_task: selectedTaskID } : {}),
            subject: taskForm.text.trim(),
            exp_start_date: taskForm.start,
            exp_end_date: taskForm.end,
            is_group: taskForm.isParent ? 1 : 0,
            priority: taskForm.priority
          }
          : {
            subject: taskForm.text.trim(),
            exp_start_date: taskForm.start,
            exp_end_date: taskForm.end,
            is_group: taskForm.isParent ? 1 : 0,
            priority: taskForm.priority
          })
      });
      if (!response.ok) throw new Error(isCreating ? "Gagal membuat task." : "Gagal menyimpan perubahan task.");
      await loadGantt(projectID);
      setIsEditorOpen(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Terjadi kesalahan.");
    } finally {
      setIsSaving(false);
    }
  }

  const hasDateFilter = Boolean(filterStartDate || filterEndDate);
  const tasks = data.tasks
    .filter((task) => {
      const taskStart = dateForInput(task.start);
      const taskEnd = dateForInput(task.end);
      return (!filterStartDate || taskEnd >= filterStartDate)
        && (!filterEndDate || taskStart <= filterEndDate);
    })
    .map((task) => ({
      ...task,
      start: new Date(task.start),
      end: new Date(task.end)
    }));

  function apiFetch(input: RequestInfo | URL, init: RequestInit = {}) {
    return fetch(input, { ...init, headers: { ...init.headers, Authorization: `Bearer ${auth?.token ?? ""}` } });
  }

  if (!auth) return <LoginScreen onLogin={(session) => { localStorage.setItem("go-gantt-auth", JSON.stringify(session)); setAuth(session); }} />;
  const canEdit = auth.user.role !== "viewer";

  return (
    <main className="page">
      <header className="app-header">
        <div className="header-content">
          <p className="eyebrow">PROJECT TIMELINE</p>
          <h1>Go Gantt Hub</h1>
          <section className="toolbar" aria-label="Project selector">
            <label htmlFor="project">Project</label>
            <select id="project" value={projectID} onChange={(event) => changeProject(event.target.value)}>
              <option value="">Pilih project</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>{project.name}</option>
              ))}
            </select>
          </section>
        </div>
        <div className="cover-uploader">
          <div className="account-actions">
            {auth.user.role === "admin" ? <button className="register-button" onClick={() => setShowRegister(true)} type="button">Register user</button> : null}
            <button className="logout-button" onClick={() => { localStorage.removeItem("go-gantt-auth"); setAuth(null); }} type="button">Logout</button>
          </div>
          <div className="cover-preview">
            {coverURL ? <img alt="Cover project" onError={() => setCoverURL("")} src={coverURL} /> : <span>No cover</span>}
          </div>
          <label className="upload-cover-button">
            {isUploadingCover ? "Mengunggah..." : "Upload image"}
            <input accept="image/jpeg,image/png,image/gif,image/webp" disabled={!projectID || isUploadingCover || !canEdit} onChange={(event) => {
              const file = event.target.files?.[0];
              if (file) void uploadProjectCover(file);
              event.target.value = "";
            }} type="file" />
          </label>
        </div>
      </header>

      {error ? <p className="error" role="alert">{error}</p> : null}

      <section className="gantt-card">
        {projectID ? (
          <>
            <div className="gantt-actions">
              <div className="gantt-controls">
                {canEdit ? <button aria-label="Tambah task baru" className="add-task-button" onClick={openCreateTaskEditor} type="button">+</button> : null}
                <div className="date-filter" role="group" aria-label="Filter rentang tanggal">
                  <input
                    aria-label="Tanggal mulai filter"
                    id="filter-start-date"
                    max={filterEndDate || undefined}
                    onChange={(event) => setFilterStartDate(event.target.value)}
                    type="date"
                    value={filterStartDate}
                  />
                  <span aria-hidden="true">–</span>
                  <input
                    aria-label="Tanggal akhir filter"
                    id="filter-end-date"
                    min={filterStartDate || undefined}
                    onChange={(event) => setFilterEndDate(event.target.value)}
                    type="date"
                    value={filterEndDate}
                  />
                  {hasDateFilter ? <button className="clear-filter-button" onClick={() => { setFilterStartDate(""); setFilterEndDate(""); }} type="button">Reset</button> : null}
                </div>
              </div>
              {hasDateFilter ? <span className="filter-result">{tasks.length} task tampil</span> : null}
            </div>
            <div
              className="gantt-viewport"
              onPointerCancel={stopChartPan}
              onPointerDown={startChartPan}
              onPointerMove={moveChartPan}
              onPointerUp={stopChartPan}
            >
              <Willow>
                <Gantt
                  columns={ganttColumns}
                  init={(api) => {
                    ganttAPIRef.current = api;
                    api.on("select-task", (event) => {
                      const task = taskListRef.current.find((item) => item.id === String(event.id));
                      if (task?.type === "summary") api.exec("open-task", { id: event.id, mode: true });
                    });
                    api.intercept("show-editor", (event) => {
                    if (canEdit) openTaskEditor(String(event.id));
                      return false;
                    });
                  }}
                  tasks={tasks}
                  zoom
                />
              </Willow>
            </div>
          </>
        ) : (
          <p className="empty">Belum ada project untuk ditampilkan.</p>
        )}
      </section>

      {isEditorOpen ? (
        <div className="modal-backdrop" onMouseDown={(event) => {
          if (event.target === event.currentTarget) closeTaskEditor();
        }} role="presentation">
          <section aria-labelledby="edit-task-title" aria-modal="true" className="task-modal" role="dialog">
            <div className="modal-header">
              <div>
                <p className="eyebrow">{editorMode === "edit" ? "EDIT TIMELINE" : editorMode === "create-child" ? "ADD CHILD TASK" : "ADD TASK"}</p>
                <h2 id="edit-task-title">{editorMode === "edit" ? "Edit task" : editorMode === "create-child" ? "Tambah child task" : "Tambah task"}</h2>
              </div>
              <button aria-label="Tutup editor" className="close-button" disabled={isSaving} onClick={closeTaskEditor} type="button">×</button>
            </div>

            <form className="task-form" onSubmit={saveTask}>
              {editorMode === "create-child" ? <p className="parent-note">Parent: {parentTaskTitle}</p> : null}
              <label htmlFor="title">Title</label>
              <input autoFocus id="title" disabled={isSaving} onChange={(event) => setTaskForm({ ...taskForm, text: event.target.value })} required value={taskForm.text} />

              <div className="date-fields">
                <label htmlFor="start-date">Start date
                  <input id="start-date" disabled={isSaving} onChange={(event) => setTaskForm({ ...taskForm, start: event.target.value })} required type="date" value={taskForm.start} />
                </label>
                <label htmlFor="end-date">End date
                  <input id="end-date" disabled={isSaving} onChange={(event) => setTaskForm({ ...taskForm, end: event.target.value })} required type="date" value={taskForm.end} />
                </label>
              </div>

              <label htmlFor="priority">Priority</label>
              <select disabled={isSaving} id="priority" onChange={(event) => setTaskForm({ ...taskForm, priority: event.target.value })} value={taskForm.priority}>
                <option value="Low">Low</option>
                <option value="Medium">Medium</option>
                <option value="High">High</option>
                <option value="Urgent">Urgent</option>
              </select>

              {editorMode !== "create-child" ? (
                <label className="parent-checkbox" htmlFor="is-parent">
                  <input checked={taskForm.isParent} disabled={isSaving} id="is-parent" onChange={(event) => setTaskForm({ ...taskForm, isParent: event.target.checked })} type="checkbox" />
                  Jadikan sebagai parent task
                </label>
              ) : null}

              {editorMode === "edit" && taskForm.isParent ? (
                <button className="child-button" disabled={isSaving} onClick={openCreateChildEditor} type="button">Add child</button>
              ) : null}

              <button className="save-button" disabled={isSaving} type="submit">
                {isSaving ? "Menyimpan..." : editorMode === "create-child" ? "Buat child task" : editorMode === "create-task" ? "Buat task" : "Simpan perubahan"}
              </button>
            </form>
          </section>
        </div>
      ) : null}
      {showRegister ? <RegisterModal token={auth.token} onClose={() => setShowRegister(false)} /> : null}
    </main>
  );
}

function LoginScreen({ onLogin }: { onLogin: (session: AuthSession) => void }) {
  const [email, setEmail] = useState(""); const [password, setPassword] = useState(""); const [error, setError] = useState("");
  async function submit(event: FormEvent<HTMLFormElement>) { event.preventDefault(); const response = await fetch("/api/auth/login", { method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify({email,password}) }); if (!response.ok) { setError("Email atau password salah."); return; } onLogin(await response.json() as AuthSession); }
  return <main className="login-page"><section className="landing"><p className="eyebrow">PROJECT MANAGEMENT</p><h1>Go Gantt Hub</h1><p>Rencanakan, pantau, dan kelola timeline project Anda.</p></section><form className="login-card" onSubmit={submit}><h2>Masuk</h2>{error ? <p className="error">{error}</p> : null}<label>Email<input onChange={(e)=>setEmail(e.target.value)} required value={email} /></label><label>Password<input onChange={(e)=>setPassword(e.target.value)} required type="password" value={password} /></label><button className="save-button" type="submit">Login</button></form></main>;
}

function RegisterModal({ token, onClose }: { token: string; onClose: () => void }) {
  const [email,setEmail]=useState(""); const [password,setPassword]=useState(""); const [role,setRole]=useState("editor"); const [error,setError]=useState("");
  async function submit(e: FormEvent<HTMLFormElement>) { e.preventDefault(); const r=await fetch("/api/auth/register",{method:"POST",headers:{"Content-Type":"application/json",Authorization:`Bearer ${token}`},body:JSON.stringify({email,password,role})}); if(!r.ok){setError("Gagal membuat akun. Pastikan email belum digunakan.");return;} onClose(); }
  return <div className="modal-backdrop"><section className="task-modal"><div className="modal-header"><h2>Register user</h2><button className="close-button" onClick={onClose} type="button">×</button></div><form className="task-form" onSubmit={submit}>{error?<p className="error">{error}</p>:null}<label>Email<input onChange={e=>setEmail(e.target.value)} required value={email}/></label><label>Password<input minLength={6} onChange={e=>setPassword(e.target.value)} required type="password" value={password}/></label><label>Role<select onChange={e=>setRole(e.target.value)} value={role}><option value="editor">Editor</option><option value="viewer">Viewer</option></select></label><button className="save-button" type="submit">Buat akun</button></form></section></div>;
}

export default App;
