function StatsCards({ stats }) {
  const cards = [
    { label: "Total Tasks", value: stats.total },
    { label: "Pending", value: stats.pending },
    { label: "Processing", value: stats.processing },
    { label: "Completed", value: stats.completed },
    { label: "In Review", value: stats.inReview },
    { label: "Reviewed", value: stats.reviewed },
    { label: "Review %", value: `${stats.reviewPercentage}%` },
  ];

  return (
    <div className="cards-grid">
      {cards.map((card) => (
        <div className="card" key={card.label}>
          <div className="card-label">{card.label}</div>
          <div className="card-value">{card.value}</div>
        </div>
      ))}
    </div>
  );
}

export default StatsCards;
