import { useEffect, useMemo, useState } from "react";
import StatsCards from "../components/StatsCards";
import TaskTable from "../components/TaskTable";

const API_BASE = "http://localhost:8080";

const defaultStats = {
  total: 0,
  pending: 0,
  processing: 0,
  completed: 0,
  inReview: 0,
  reviewed: 0,
  reviewPercentage: 10,
};

function App() {
  const [tasks, setTasks] = useState([]);
  const [stats, setStats] = useState(defaultStats);
  const [percentageInput, setPercentageInput] = useState(10);
  const [message, setMessage] = useState("");

  const sortedTasks = useMemo(() => {
    return [...tasks].sort((a, b) => a.id - b.id);
  }, [tasks]);

  const refreshData = async () => {
    try {
      const [tasksRes, statsRes] = await Promise.all([
        fetch(`${API_BASE}/tasks`),
        fetch(`${API_BASE}/stats`),
      ]);

      if (tasksRes.ok) {
        setTasks(await tasksRes.json());
      }
      if (statsRes.ok) {
        const statsData = await statsRes.json();
        setStats(statsData);
        setPercentageInput(statsData.reviewPercentage);
      }
    } catch (error) {
      setMessage("Failed to connect to backend.");
    }
  };

  useEffect(() => {
    refreshData();
    const timer = setInterval(refreshData, 2000);
    return () => clearInterval(timer);
  }, []);

  const generateTasks = async () => {
    setMessage("");
    const response = await fetch(`${API_BASE}/generate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ count: 100 }),
    });
    const data = await response.json();
    setMessage(data.message);
    refreshData();
  };

  const startPipeline = async () => {
    setMessage("");
    const response = await fetch(`${API_BASE}/start`, { method: "POST" });
    const data = await response.json();
    setMessage(data.message);
    refreshData();
  };

  const updatePercentage = async () => {
    setMessage("");
    const allowed = [5, 10, 20, 30];
    const value = Number(percentageInput);

    if (!allowed.includes(value)) {
      setMessage("Use one of these values: 5, 10, 20, 30");
      return;
    }

    const response = await fetch(`${API_BASE}/review-percentage`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ percentage: value }),
    });

    const data = await response.json();
    setMessage(data.message);
    refreshData();
  };

  return (
    <div className="page">
      <header>
        <h1>Quality Control Pipeline</h1>
        <p>Internal operations view for task processing and review sampling.</p>
      </header>

      <section className="controls">
        <button onClick={generateTasks}>Generate 100 Tasks</button>
        <button onClick={startPipeline}>Start Workers</button>

        <div className="percentage-control">
          <label htmlFor="reviewPercentage">Review Percentage</label>
          <input
            id="reviewPercentage"
            type="number"
            min="5"
            max="30"
            step="5"
            value={percentageInput}
            onChange={(event) => setPercentageInput(event.target.value)}
          />
          <button onClick={updatePercentage}>Apply</button>
        </div>
      </section>

      {message && <div className="message">{message}</div>}

      <StatsCards stats={stats} />

      <section>
        <h2>Tasks</h2>
        <TaskTable tasks={sortedTasks} />
      </section>
    </div>
  );
}

export default App;
