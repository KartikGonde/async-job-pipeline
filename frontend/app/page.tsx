import WorkloadGenerator from "@/components/WorkloadGenerator";
import SystemTelemetry from "@/components/SystemTelemetry";
import FailureGraveyard from "@/components/FailureGraveyard";
import ArchitectureGraph from "@/components/ArchitectureGraph";
import WorkerNodes from "@/components/WorkerNodes";
import PipelineViewer from "@/components/PipelineViewer";
import EventStream from "@/components/EventStream";

export default function Home() {
  return (
    <div className="max-w-[1400px] mx-auto px-4 py-8 space-y-6">
      <div className="mb-8">
        <h1 className="text-4xl outfit-font font-extrabold tracking-tight text-transparent bg-clip-text bg-gradient-to-r from-purple-400 to-cyan-400">
          Priority Job Pipeline
        </h1>
        <p className="text-sm font-medium text-muted-foreground mt-2">
          An asynchronous workload orchestration engine
        </p>
      </div>

      {/* Row 1: Job Flow Diagram (full width) */}
      <ArchitectureGraph />

      {/* Row 2: Submit Form + Enhanced Metrics */}
      <div className="grid grid-cols-1 lg:grid-cols-[350px_1fr] gap-4">
        <WorkloadGenerator />
        <SystemTelemetry />
      </div>

      {/* Row 3: Processor Pool (full width) */}
      <WorkerNodes />

      {/* Row 4: Pipeline Contents + Activity Log */}
      <div className="grid grid-cols-1 lg:grid-cols-[350px_1fr] gap-4">
        <PipelineViewer />
        <EventStream />
      </div>

      {/* Row 5: Failed Jobs Table (full width) */}
      <FailureGraveyard />
    </div>
  );
}
