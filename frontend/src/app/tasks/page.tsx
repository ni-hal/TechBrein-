"use client";
import { useEffect, useState, Suspense } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import api from "@/lib/api";

interface Task {
  id: number;
  title: string;
  description: string;
  status: string;
  project_id: number;
  assigned_to: number | null;
  due_date: string | null;
}

const STATUS_COLORS: Record<string, string> = {
  todo: "bg-gray-100 text-gray-700",
  in_progress: "bg-yellow-100 text-yellow-700",
  done: "bg-green-100 text-green-700",
};

function TasksContent() {
  const router = useRouter();
  const params = useSearchParams();
  const projectId = params.get("project_id");

  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [statusFilter, setStatusFilter] = useState("");

  const [form, setForm] = useState({
    title: "", description: "", project_id: projectId || "", due_date: "",
  });

  useEffect(() => {
    if (!localStorage.getItem("token")) { router.push("/login"); return; }
    fetchTasks();
  }, [statusFilter]);

  async function fetchTasks() {
    setLoading(true);
    const q = new URLSearchParams();
    if (projectId) q.set("project_id", projectId);
    if (statusFilter) q.set("status", statusFilter);
    try {
      const { data } = await api.get(`/tasks?${q}`);
      setTasks(data.data);
    } finally {
      setLoading(false);
    }
  }

  async function createTask(e: React.FormEvent) {
    e.preventDefault();
    await api.post("/tasks", {
      title: form.title,
      description: form.description,
      project_id: Number(form.project_id),
      due_date: form.due_date ? new Date(form.due_date).toISOString() : null,
    });
    setShowModal(false);
    setForm({ title: "", description: "", project_id: projectId || "", due_date: "" });
    fetchTasks();
  }

  async function updateStatus(id: number, status: string) {
    await api.patch(`/tasks/${id}/status`, { status });
    fetchTasks();
  }

  return (
    <div className="max-w-4xl mx-auto p-6">
      <div className="flex justify-between items-center mb-6">
        <div className="flex items-center space-x-3">
          <button onClick={() => router.push("/projects")} className="text-blue-600 hover:underline text-sm">
            ← Projects
          </button>
          <h1 className="text-3xl font-bold">Tasks</h1>
        </div>
        <button
          onClick={() => setShowModal(true)}
          className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"
        >
          New Task
        </button>
      </div>

      <div className="mb-4 flex space-x-2">
        {["", "todo", "in_progress", "done"].map((s) => (
          <button
            key={s}
            onClick={() => setStatusFilter(s)}
            className={`px-3 py-1 rounded text-sm border ${statusFilter === s ? "bg-blue-600 text-white border-blue-600" : "border-gray-300"}`}
          >
            {s || "All"}
          </button>
        ))}
      </div>

      {loading ? (
        <p className="text-gray-500">Loading...</p>
      ) : (
        <div className="space-y-3">
          {tasks.map((t) => (
            <div key={t.id} className="bg-white shadow rounded p-4">
              <div className="flex justify-between items-start">
                <div>
                  <h2 className="font-semibold">{t.title}</h2>
                  {t.description && <p className="text-gray-600 text-sm mt-1">{t.description}</p>}
                  {t.due_date && (
                    <p className="text-gray-400 text-xs mt-1">
                      Due: {new Date(t.due_date).toLocaleDateString()}
                    </p>
                  )}
                </div>
                <select
                  value={t.status}
                  onChange={(e) => updateStatus(t.id, e.target.value)}
                  className={`text-xs px-2 py-1 rounded font-medium border-0 ${STATUS_COLORS[t.status]}`}
                >
                  <option value="todo">Todo</option>
                  <option value="in_progress">In Progress</option>
                  <option value="done">Done</option>
                </select>
              </div>
            </div>
          ))}
          {tasks.length === 0 && (
            <p className="text-gray-500 text-center py-8">No tasks found.</p>
          )}
        </div>
      )}

      {showModal && (
        <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-50">
          <form
            onSubmit={createTask}
            className="bg-white rounded-lg shadow-xl p-6 w-full max-w-md space-y-4"
          >
            <h2 className="text-xl font-semibold">Create Task</h2>
            <input
              placeholder="Title"
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
              required
              className="w-full border rounded px-3 py-2"
            />
            <textarea
              placeholder="Description"
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
              className="w-full border rounded px-3 py-2"
            />
            <input
              type="number"
              placeholder="Project ID"
              value={form.project_id}
              onChange={(e) => setForm({ ...form, project_id: e.target.value })}
              required
              className="w-full border rounded px-3 py-2"
            />
            <input
              type="date"
              value={form.due_date}
              onChange={(e) => setForm({ ...form, due_date: e.target.value })}
              className="w-full border rounded px-3 py-2"
            />
            <div className="flex space-x-2">
              <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
                Create
              </button>
              <button
                type="button"
                onClick={() => setShowModal(false)}
                className="px-4 py-2 rounded border"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}

export default function TasksPage() {
  return (
    <Suspense fallback={<p className="p-6">Loading...</p>}>
      <TasksContent />
    </Suspense>
  );
}
