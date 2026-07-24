import type { BillingInterval } from "../../lib/stripe";

type Props = {
  value: BillingInterval;
  options: BillingInterval[];
  onChange: (value: BillingInterval) => void;
  disabled?: boolean;
  savingsPercent?: number | null;
};

const LABELS: Record<BillingInterval, string> = {
  monthly: "Monthly",
  yearly: "Yearly",
};

export function BillingIntervalToggle({
  value,
  options,
  onChange,
  disabled = false,
  savingsPercent,
}: Props) {
  if (options.length <= 1) {
    return null;
  }

  return (
    <div className="flex flex-col items-center gap-2">
      <div
        className="inline-flex rounded-full border border-border bg-surface-muted p-1"
        role="group"
        aria-label="Billing interval"
      >
        {options.map((option) => (
          <button
            key={option}
            type="button"
            disabled={disabled}
            onClick={() => onChange(option)}
            className={`rounded-full px-5 py-1.5 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-50 ${
              value === option
                ? "bg-brand-600 text-text-on-brand"
                : "text-text-secondary hover:text-text"
            }`}
          >
            {LABELS[option]}
          </button>
        ))}
      </div>
      {savingsPercent != null && savingsPercent > 0 ? (
        <p className="text-xs text-text-muted">
          Save {savingsPercent}% with yearly billing
        </p>
      ) : null}
    </div>
  );
}
