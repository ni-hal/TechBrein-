"use client";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import api from "@/lib/api";

interface Project {
  id: number;
  name: string;
  description: string;
  created_at: string;
}

export default function ProjectsPage() {
  const router = useRouter();
  const [projects, setProjects] = useState<Project[]>([]);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!localStorage.getItem("token")) { router.push("/login"); return; }
    fetchProjects();
  }, []);

  async function fetchProjects() {
    setLoading(true);
    try {
      const { data } = await api.get("/projects");
      setProjects(data.data);
    } catch {
      router.push("/login");
    } finally {
      setLoading(false);
    }
  }

  async function createProject(e: React.FormEvent) {
    e.preventDefault();
    await api.post("/projects", { name, description });
    setName(""); setDescription(""); setShowForm(false);
    fetchProjects();
  }

  function logout() {
    localStorage.removeItem("token");
    router.push("/login");
  }

  return (
    <div className="max-w-4xl mx-auto p-6">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-3xl font-bold">Projects</h1>
        <div className="space-x-2">
          <button
            onClick={() => setShowForm(!showForm)}
            className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"
          >
            New Project
          </button>
          <button onClick={logout} className="text-gray-500 hover:text-gray-700 px-3 py-2">
            Logout
          </button>
        </div>
      </div>

      {showForm && (
        <form onSubmit={createProject} className="bg-white shadow rounded p-4 mb-6 space-y-3">
          <h2 className="font-semibold">Create Project</h2>
          <input
            placeholder="Name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            className="w-full border rounded px-3 py-2"
          />
          <textarea
            placeholder="Description"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            className="w-full border rounded px-3 py-2"
          />
          <div className="flex space-x-2">
            <button type="submit" className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700">
              Create
            </button>
            <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 rounded border">
              Cancel
            </button>
          </div>
        </form>
      )}

      {loading ? (
        <p className="text-gray-500">Loading...</p>
      ) : (
        <div className="grid gap-4">
          {projects.map((p) => (
            <div
              key={p.id}
              onClick={() => router.push(`/tasks?project_id=${p.id}`)}
              className="bg-white shadow rounded p-4 cursor-pointer hover:shadow-md transition"
            >
              <h2 className="text-xl font-semibold">{p.name}</h2>
              <p className="text-gray-600 text-sm mt-1">{p.description}</p>
              <p className="text-gray-400 text-xs mt-2">
                Created {new Date(p.created_at).toLocaleDateString()}
              </p>
            </div>
          ))}
          {projects.length === 0 && (
            <p className="text-gray-500 text-center py-8">No projects yet. Create one!</p>
          )}
        </div>
      )}
    </div>
  );
}
