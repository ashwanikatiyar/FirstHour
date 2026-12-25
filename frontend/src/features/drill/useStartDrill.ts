import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { SLOW_REQUEST_MS } from "@/constants/api";
import { messageOf } from "@/lib/errors";
import { toWatchLink } from "@/mappers/watchLink";
import type { Cast } from "@/mappers/drill";
import { startDrill } from "@/services/drills";

/** Starts a drill and opens its live page. */
export function useStartDrill() {
  const router = useRouter();
  const [slow, setSlow] = useState(false);
  const { mutate, isPending, isSuccess, error, variables } = useMutation({
    mutationFn: startDrill,
    onSuccess: (drill) => router.push(toWatchLink(drill)),
  });

  useEffect(() => {
    if (!isPending) return;
    const timer = setTimeout(() => setSlow(true), SLOW_REQUEST_MS);
    return () => {
      clearTimeout(timer);
      setSlow(false);
    };
  }, [isPending]);

  return {
    start: (cast: Cast) => mutate(cast),
    /** The choice that is being started, if any. */
    starting: isPending || isSuccess ? variables : undefined,
    slow,
    problem: error ? messageOf(error) : undefined,
  };
}
