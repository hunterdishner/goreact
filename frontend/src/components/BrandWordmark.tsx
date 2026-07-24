import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { BRAND_NAME } from "../lib/brand";

type BrandWordmarkProps = {
  className?: string;
  onDark?: boolean;
};

export function BrandWordmark({ className = "", onDark = false }: BrandWordmarkProps) {
  return (
    <span
      className={`font-semibold tracking-tight ${onDark ? "text-text-on-brand" : "text-text"} ${className}`}
    >
      {BRAND_NAME}
    </span>
  );
}

type NavLinkProps = {
  to: string;
  children: ReactNode;
};

export function NavLink({ to, children }: NavLinkProps) {
  return (
    <Link
      to={to}
      className="text-sm font-medium text-text-secondary transition hover:text-text"
    >
      {children}
    </Link>
  );
}
