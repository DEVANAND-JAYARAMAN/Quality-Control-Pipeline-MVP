function TaskTable({ tasks }) {
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Task ID</th>
            <th>Status</th>
            <th>Operator</th>
            <th>Reviewer</th>
          </tr>
        </thead>
        <tbody>
          {tasks.map((task) => (
            <tr key={task.id}>
              <td>{task.id}</td>
              <td>{task.status}</td>
              <td>{task.operator || "-"}</td>
              <td>{task.reviewer || "-"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default TaskTable;
