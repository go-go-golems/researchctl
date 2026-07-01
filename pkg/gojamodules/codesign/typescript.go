package codesign

const codesignDTS = `export type JsonObject = Record<string, unknown>;
export interface RunSpec { schemaVersion: number; kind: "CodesignRun"; name: string; experimentId: string; backend: string; topology: TopologySpec; workload: WorkloadSpec; policy: PolicySpec; metrics?: MetricSpec[]; }
export interface TopologySpec { devices: DeviceSpec[]; }
export interface DeviceSpec { id: string; type: string; config?: JsonObject; }
export interface WorkloadSpec { type: string; count: number; interarrivalNs: number; stages: StageSpec[]; }
export interface StageSpec { id: string; computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[]; }
export interface PolicySpec { id?: string; type: string; config?: JsonObject; }
export interface MetricSpec { id: string; type: string; config?: JsonObject; }
export interface ValidationIssue { code: string; path: string; message: string; }
export interface ValidationResult { issues: ValidationIssue[]; }
export interface Event { runId: string; eventId: string; eventType: string; tsNs: number; requestId?: string; taskId?: string; deviceId?: string; metadata?: JsonObject; }
export interface MetricResult { id: string; value: unknown; unit?: string; }
export interface RunResult { runId: string; events: Event[]; metrics: MetricResult[]; }
export interface RunOptions { runId?: string; }
export interface ManifestOptions { startedAt?: string; projectId?: string; }
export interface WriteArtifactsOptions extends ManifestOptions { out?: string; events?: boolean; }
export interface ArtifactRef { type: string; path: string; description?: string; }
export interface RunManifest { schemaVersion: number; runId: string; experimentId: string; projectId?: string; backend: string; startedAt: string; eventCount: number; metrics: MetricResult[]; artifacts?: ArtifactRef[]; configHash?: string; }
export interface WriteResult { rootDir: string; runDir: string; runSpecPath: string; manifestPath: string; eventsPath?: string; manifest: RunManifest; }
export type FragmentFn<T = any> = (builder: T) => void | T;
export type RunSpecLike = RunSpec | RunSpecBuilder | { toSpec(): RunSpec };
export interface RunSpecBuilder { experiment(id: string): this; backend(name: string): this; tag(...tags: string[]): this; meta(key: string, value: unknown): this; topology(fn: FragmentFn<TopologyBuilder>): this; workload(fn: FragmentFn<WorkloadBuilder>): this; policy(type: string, config?: JsonObject): this; metrics(fn: FragmentFn<MetricsBuilder>): this; use(fragment: FragmentFn<RunSpecBuilder>): this; validate(): ValidationResult; toSpec(): RunSpec; run(options?: RunOptions): RunResult; }
export interface TopologyBuilder { device(id: string, type: string, config?: JsonObject): this; cpu(id: string, config?: { speed?: number; lanes?: number }): this; accelerator(id: string, config?: { speed?: number; setupNs?: number; lanes?: number }): this; bandwidthDevice(id: string, config: { speed: number; bandwidthBytesPerNs: number; setupNs?: number }): this; use(fragment: FragmentFn<TopologyBuilder>): this; }
export interface WorkloadBuilder { fixed(config: { count: number; interarrivalNs?: number }): this; stage(id: string, config: { computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[] }): this; use(fragment: FragmentFn<WorkloadBuilder>): this; }
export interface MetricsBuilder { metric(id: string, type?: string, config?: JsonObject): this; latencyP95(id?: string): this; requestCount(id?: string): this; tasksByDevice(id?: string): this; use(fragment: FragmentFn<MetricsBuilder>): this; }
export function runSpec(name: string): RunSpecBuilder;
export function validateRun(input: RunSpecLike): ValidationResult;
export function toSpec(input: RunSpecLike): RunSpec;
export function run(input: RunSpecLike, options?: RunOptions): RunResult;
export function manifest(input: RunSpecLike, result: RunResult, options?: ManifestOptions): RunManifest;
export function writeArtifacts(input: RunSpecLike, result: RunResult, options?: WriteArtifactsOptions): WriteResult;
export function configHash(input: RunSpecLike): string;
export function summarize(result: RunResult): string;`
