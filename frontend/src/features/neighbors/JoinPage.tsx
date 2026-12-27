"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { Field, Form, FormPage, Select } from "@/components/FormPage";
import { messageOf } from "@/lib/errors";
import type { Community, SignUp } from "@/mappers/community";
import { getCommunity, signUp } from "@/services/community";
import styles from "./JoinPage.module.css";

export function JoinPage() {
  const community = useQuery({ queryKey: ["community"], queryFn: ({ signal }) => getCommunity(signal), retry: false });
  const join = useMutation({ mutationFn: signUp });

  if (community.isPending) return <FormPage title="Become a neighbor" lead="One moment…">{null}</FormPage>;
  if (community.isError) return <FormPage title="Become a neighbor" lead={messageOf(community.error)}>{null}</FormPage>;
  if (!community.data) return <HowItWorks />;
  if (join.data) return <CallToConfirm signUp={join.data} />;
  return (
    <JoinForm
      community={community.data}
      busy={join.isPending}
      problem={join.error ? messageOf(join.error) : undefined}
      onJoin={join.mutate}
    />
  );
}

interface JoinFormProps {
  community: Community;
  busy: boolean;
  problem?: string;
  onJoin(choice: { near: string; language: string; agreedTo: string }): void;
}

function JoinForm({ community, busy, problem, onJoin }: JoinFormProps) {
  const { name, places, languages, consent } = community;
  return (
    <FormPage
      title={`Become a neighbor in ${name}`}
      lead="When somebody goes missing, FirstHour phones the people nearby. You say what you saw, or take a look around."
    >
      <Form
        action="Get my code"
        busy={busy}
        problem={problem}
        onSubmit={(values) =>
          onJoin({ near: text(values, "near"), language: text(values, "language"), agreedTo: consent.version })
        }
      >
        <Field id="near" label="Which place is closest to your home?" hint="We never ask for your address.">
          <Select id="near" options={places.map((place) => ({ value: place.id, label: capitalize(place.name) }))} />
        </Field>
        <Field id="language" label="Which language should the call be in?">
          <Select id="language" options={languages.map((tag) => ({ value: tag, label: languageNames.of(tag) ?? tag }))} />
        </Field>
        <div className={styles.consent}>
          <input type="checkbox" id="agree" name="agree" required />
          <label htmlFor="agree">{consent.text}</label>
        </div>
      </Form>
    </FormPage>
  );
}

function CallToConfirm({ signUp: { phone, code, openUntil } }: { signUp: SignUp }) {
  return (
    <FormPage title="Now call us once" lead="Use the phone that we may call. That way, nobody can sign up somebody else.">
      <ol className={styles.steps}>
        <li>
          Call{" "}
          <a href={phone.link} className={styles.big}>
            {phone.label}
          </a>
        </li>
        <li>
          Enter the code <strong className={styles.big}>{code}</strong>
        </li>
      </ol>
      <p>The code works until {clock.format(openUntil)}. Your number appears nowhere on this site and is stored encrypted.</p>
    </FormPage>
  );
}

/** What visitors of a demo see, where nobody can really sign up. */
function HowItWorks() {
  return (
    <FormPage
      title="How neighbors join"
      lead="This is a public demo with an invented missing person, so nobody can sign up and no phone numbers are collected. In a real community, joining works like this."
    >
      <ol className={styles.steps}>
        <li>You choose the place closest to your home and your language. You never give an address.</li>
        <li>You read and accept that FirstHour may call you with an AI voice, only when somebody from your community is missing.</li>
        <li>You call FirstHour once from your own phone and enter a code. Nobody can sign up a phone that is not theirs.</li>
        <li>You can leave at any time: tell the agent to stop calling, or call the same number and enter 0000.</li>
      </ol>
    </FormPage>
  );
}

const text = (values: FormData, name: string) => String(values.get(name) ?? "");
const capitalize = (name: string) => name.charAt(0).toUpperCase() + name.slice(1);
const languageNames = new Intl.DisplayNames("en-US", { type: "language" });
const clock = new Intl.DateTimeFormat("en-US", { hour: "numeric", minute: "2-digit" });
