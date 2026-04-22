"use client";

import { useEffect, useState, useRef } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { usePolling } from "@/lib/hooks";
import { getPipelines } from "@/lib/api";
import { DelayedEntry, Job } from "@/lib/types";
import { Clock, Zap } from "lucide-react";

function CountdownTimer({ executeAt }: { executeAt: number }) {
  const [remaining, setRemaining] = useState(0);
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    const tick = () => {
      const left = Math.max(0, Math.floor(executeAt - Date.now() / 1000));
      setRemaining(left);
    };
    tick();
    intervalRef.current = setInterval(tick, 1000);
    return () => {
      if (intervalRef.current) clearInterval(intervalRef.current);
    };
  }, [executeAt]);

  return (
    <span className="text-xs tabular-nums text-amber-400">
      {remaining}s
    </span>
  );
}

function ReadyJobRow({ job }: { job: Job }) {
  return (
    <motion.div
      initial={{ opacity: 0, x: -20 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 20 }}
      className="flex items-center justify-between py-1.5 px-2 rounded bg-background/50"
    >
      <code className="text-xs text-foreground truncate max-w-[140px]">{job.id}</code>
      <Badge variant="info" className="text-[10px]">P{job.priority}</Badge>
    </motion.div>
  );
}

function DelayedJobRow({ entry }: { entry: DelayedEntry }) {
  return (
    <motion.div
      initial={{ opacity: 0, x: -20 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 20 }}
      className="flex items-center justify-between py-1.5 px-2 rounded bg-background/50"
    >
      <code className="text-xs text-foreground truncate max-w-[120px]">{entry.job.id}</code>
      <div className="flex items-center gap-2">
        <Badge variant="info" className="text-[10px]">P{entry.job.priority}</Badge>
        <CountdownTimer executeAt={entry.execute_at} />
      </div>
    </motion.div>
  );
}

export default function PipelineViewer() {
  const { data: pipelines } = usePolling(getPipelines, 2000);

  if (!pipelines) return null;

  const ready = pipelines.ready || [];
  const delayed = pipelines.delayed || [];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Pipeline Contents</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div>
          <div className="flex items-center gap-1.5 mb-2">
            <Zap className="w-3.5 h-3.5 text-blue-400" />
            <span className="text-xs font-medium text-muted-foreground">Ready Pipeline ({ready.length})</span>
          </div>
          <div className="space-y-1 max-h-[200px] overflow-y-auto">
            <AnimatePresence mode="popLayout">
              {ready.length === 0 ? (
                <p className="text-xs text-muted-foreground italic px-2">Empty</p>
              ) : (
                ready.map((t) => <ReadyJobRow key={t.id} job={t} />)
              )}
            </AnimatePresence>
          </div>
        </div>

        <div className="border-t border-border pt-3">
          <div className="flex items-center gap-1.5 mb-2">
            <Clock className="w-3.5 h-3.5 text-amber-400" />
            <span className="text-xs font-medium text-muted-foreground">Delayed Pipeline ({delayed.length})</span>
          </div>
          <div className="space-y-1 max-h-[200px] overflow-y-auto">
            <AnimatePresence mode="popLayout">
              {delayed.length === 0 ? (
                <p className="text-xs text-muted-foreground italic px-2">Empty</p>
              ) : (
                delayed.map((e) => <DelayedJobRow key={e.job.id} entry={e} />)
              )}
            </AnimatePresence>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
