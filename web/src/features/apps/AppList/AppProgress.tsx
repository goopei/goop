type AppProgressProps = {
  value: number;
  total?: number;
};

export default function AppProgress({ value, total = 5 }: AppProgressProps) {
  return (
    <div
      className="app-progress"
      role="progressbar"
      aria-label="Progress"
      aria-valuemin={0}
      aria-valuemax={total}
      aria-valuenow={value}
    >
      {Array.from({ length: total }, (_, index) => (
        <span key={index} data-filled={index < value || undefined} />
      ))}
    </div>
  );
}
