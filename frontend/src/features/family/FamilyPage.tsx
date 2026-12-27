"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { Field, Form, FormPage, Select } from "@/components/FormPage";
import { WEARING_LONGEST } from "@/constants/limits";
import { messageOf } from "@/lib/errors";
import { toWatchLink } from "@/mappers/watchLink";
import { getCommunity, startSearch } from "@/services/community";
import styles from "./FamilyPage.module.css";

const TITLE = "Start a search";

/** Where a family that has registered somebody starts a real search. */
export function FamilyPage() {
  const router = useRouter();
  const community = useQuery({ queryKey: ["community"], queryFn: ({ signal }) => getCommunity(signal), retry: false });
  const start = useMutation({ mutationFn: startSearch, onSuccess: (search) => router.push(toWatchLink(search)) });

  if (community.isPending) return <FormPage title={TITLE} lead="One moment…">{null}</FormPage>;
  if (community.isError) return <FormPage title={TITLE} lead={messageOf(community.error)}>{null}</FormPage>;
  if (!community.data) return <HowItWorks />;

  return (
    <FormPage title={TITLE} lead={`We will call the neighbors in ${community.data.name}, the closest ones first.`}>
      <Emergency />
      <Form
        action="Call the neighbors"
        busy={start.isPending || start.isSuccess}
        problem={start.error ? messageOf(start.error) : undefined}
        onSubmit={(values) => {
          const text = (name: string) => String(values.get(name) ?? "");
          start.mutate({
            person: text("person").trim(),
            passphrase: text("passphrase"),
            lastSeen: text("last-seen"),
            minutesAgo: Math.round(Number(text("minutes-ago"))),
            wearing: text("wearing"),
          });
        }}
      >
        <Field id="person" label="Name you registered them with">
          <input id="person" name="person" required autoComplete="off" autoCapitalize="none" spellCheck={false} />
        </Field>
        <Field id="passphrase" label="Your family’s passphrase" hint="Capital letters and extra spaces do not matter.">
          <input id="passphrase" name="passphrase" type="password" required autoComplete="off" aria-describedby="passphrase-hint" />
        </Field>
        <Field id="last-seen" label="Where were they last seen?">
          <Select id="last-seen" options={community.data.places.map(({ id, name }) => ({ value: id, label: name }))} />
        </Field>
        <Field id="minutes-ago" label="How many minutes ago?">
          <input id="minutes-ago" name="minutes-ago" type="number" inputMode="numeric" min={0} max={1440} step={1} required />
        </Field>
        <Field id="wearing" label="What are they wearing today?" hint="Every neighbor hears this, for example: a blue cardigan.">
          <input id="wearing" name="wearing" required maxLength={WEARING_LONGEST} autoComplete="off" aria-describedby="wearing-hint" />
        </Field>
      </Form>
    </FormPage>
  );
}

const Emergency = () => (
  <p className={styles.emergency}>
    <strong>Call 911 first.</strong> FirstHour helps in the meantime. It does not call the police for you.
  </p>
);

function HowItWorks() {
  return (
    <FormPage
      title="How a real search starts"
      lead="This public demo only runs practice drills. In a real community, a search is protected, because looking for somebody can also be misused."
    >
      <Emergency />
      <ul className={styles.rules}>
        <li>A family registers the person in advance, with what they look like and what calms them.</li>
        <li>Only somebody who knows the family’s passphrase can start a search.</li>
        <li>Neighbors hear only the place they should look at, never who reported it.</li>
        <li>Whoever finds the person is connected with the family by phone. The agent then leaves the call.</li>
      </ul>
    </FormPage>
  );
}
