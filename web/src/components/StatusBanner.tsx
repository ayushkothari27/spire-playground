interface Props {
  error: string | undefined;
  updatedAt: Date | undefined;
}

/** Top bar showing whether live data is flowing, or why it isn't. */
export function StatusBanner({ error, updatedAt }: Props) {
  if (error) {
    return (
      <div className="banner banner--error" role="alert">
        <span className="dot dot--red" /> {error}. Retrying every 2 seconds
        {updatedAt && ` · showing data from ${updatedAt.toLocaleTimeString()}`}
      </div>
    );
  }
  return (
    <div className="banner" role="status">
      <span className="dot dot--green" /> Live
      {updatedAt && ` · updated ${updatedAt.toLocaleTimeString()}`}
    </div>
  );
}
