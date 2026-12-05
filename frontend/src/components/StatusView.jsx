import { Link } from 'react-router-dom'

export function Loading({ text = 'Memuat...' }) {
  return (
    <div className="state state-loading">
      <span className="spinner" />
      <span>{text}</span>
    </div>
  )
}

export function ErrorBox({ message, onRetry }) {
  return (
    <div className="state state-error">
      <p>{message}</p>
      {onRetry && (
        <button type="button" className="btn btn-secondary" onClick={onRetry}>
          Coba lagi
        </button>
      )}
    </div>
  )
}

export function Empty({ message, actionTo, actionLabel }) {
  return (
    <div className="state state-empty">
      <p>{message}</p>
      {actionTo && (
        <Link to={actionTo} className="btn btn-primary">
          {actionLabel}
        </Link>
      )}
    </div>
  )
}
