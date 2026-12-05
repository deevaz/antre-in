const LABEL = { CONFIRMED: 'Terkonfirmasi', CANCELLED: 'Dibatalkan' }

export default function StatusBadge({ status }) {
  return <span className={`badge badge-${status.toLowerCase()}`}>{LABEL[status] ?? status}</span>
}
