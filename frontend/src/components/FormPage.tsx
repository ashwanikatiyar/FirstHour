import Link from "next/link";
import type { FormEvent, ReactNode } from "react";
import { ROUTES } from "@/constants/routes";
import styles from "./FormPage.module.css";

/** One sheet of paper with a title, an introduction and whatever comes next. */
export function FormPage({ title, lead, children }: { title: string; lead: ReactNode; children: ReactNode }) {
  return (
    <main className={styles.page}>
      <article className={styles.sheet}>
        <h1>{title}</h1>
        <p className={styles.lead}>{lead}</p>
        {children}
      </article>
      <p className={styles.back}>
        <Link href={ROUTES.home}>Back to the start page</Link>
      </p>
    </main>
  );
}

interface FormProps {
  action: string;
  busy: boolean;
  problem?: string;
  onSubmit(values: FormData): void;
  children: ReactNode;
}

/** A form that says what went wrong right above its button. */
export function Form({ action, busy, problem, onSubmit, children }: FormProps) {
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!busy) onSubmit(new FormData(event.currentTarget));
  }
  return (
    <form className={styles.form} onSubmit={submit}>
      {children}
      {problem && (
        <p className={styles.problem} role="alert">
          {problem}
        </p>
      )}
      <button type="submit" aria-disabled={busy}>
        {busy ? "One moment…" : action}
      </button>
    </form>
  );
}

/** A label, an optional hint, and the control they belong to. */
export function Field({ id, label, hint, children }: { id: string; label: string; hint?: string; children: ReactNode }) {
  return (
    <div className={styles.field}>
      <label htmlFor={id}>{label}</label>
      {hint && <p id={`${id}-hint`}>{hint}</p>}
      {children}
    </div>
  );
}

interface Option {
  value: string;
  label: string;
}

export function Select({ id, options }: { id: string; options: Option[] }) {
  return (
    <select id={id} name={id} required defaultValue="">
      <option value="" disabled>
        Choose one
      </option>
      {options.map(({ value, label }) => (
        <option key={value} value={value}>
          {label}
        </option>
      ))}
    </select>
  );
}
