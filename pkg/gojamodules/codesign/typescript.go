package codesign

const codesignDTS = `export type JsonObject = Record<string, unknown>;
export interface RunSpec { schemaVersion: number; kind: "CodesignRun"; name: string; experimentId: string; backend: string; topology: TopologySpec; workload: WorkloadSpec; policy: PolicySpec; metrics?: MetricSpec[]; }
export interface TopologySpec { devices: DeviceSpec[]; }
export interface DeviceSpec { id: string; type: string; config?: JsonObject; }
export interface WorkloadSpec { type: string; count?: number; interarrivalNs?: number; config?: JsonObject; stages: StageSpec[]; }
export interface StageSpec { id: string; computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[]; accessPattern?: string; stride?: number; divergenceFactor?: number; branchCount?: number; mathCycles?: number; memoryBytes?: number; config?: JsonObject; }
export interface PolicySpec { id?: string; type: string; config?: JsonObject; }
export interface MetricSpec { id: string; type: string; config?: JsonObject; }
export interface ValidationIssue { code: string; path: string; message: string; }
export interface ValidationResult { issues: ValidationIssue[]; }
export interface Event { runId: string; eventId: string; eventType: string; tsNs: number; requestId?: string; taskId?: string; deviceId?: string; metadata?: JsonObject; }
export interface MetricResult { id: string; value: unknown; unit?: string; }
export interface RunResult { runId: string; events: Event[]; metrics: MetricResult[]; }
export interface RunOptions { runId?: string; }
export interface RuntimeContext { entry?: string; out?: string; events?: boolean; projectId?: string; runId?: string; strict?: boolean; }
export interface ManifestOptions { startedAt?: string; projectId?: string; }
export interface WriteArtifactsOptions extends ManifestOptions { out?: string; events?: boolean; }
export interface ArtifactRef { type: string; path: string; description?: string; }
export interface WriteYamlArtifactOptions { out?: string; path?: string; }
export interface RunManifest { schemaVersion: number; runId: string; experimentId: string; projectId?: string; backend: string; workloadType?: string; deviceTypes?: Record<string, string>; parentSweepId?: string; sweptValues?: JsonObject; startedAt: string; eventCount: number; metrics: MetricResult[]; artifacts?: ArtifactRef[]; configHash?: string; }
export interface WriteResult { rootDir: string; runDir: string; runSpecPath: string; manifestPath: string; eventsPath?: string; manifest: RunManifest; }
export interface AxisSpec { name: string; path: string; values: unknown[]; }
export interface SweepSpec { schemaVersion: number; kind: "CodesignSweep"; name: string; sweepId: string; base: RunSpec; axes: AxisSpec[]; }
export interface SweepCase { id: string; name: string; values: JsonObject; run: RunSpec; }
export interface SweepResult { sweepId: string; cases: Array<{ caseId: string; runId: string; values: JsonObject; manifest: RunManifest; metrics: MetricResult[] }>; artifacts?: ArtifactRef[]; }
export interface SweepOptions { out?: string; events?: boolean; }
export interface MetricComparisonRow { caseId: string; runId: string; values: JsonObject; metricValue: number; delta: number; ratio: number; improvement: number; }
export interface MetricComparison { metricId: string; baselineCase: string; rows: MetricComparisonRow[]; reductions: Record<string, number>; }
export type FragmentFn<T = any> = (builder: T) => void | T;
export type RunSpecLike = RunSpec | RunSpecBuilder | { toSpec(): RunSpec };
export interface RunSpecBuilder { experiment(id: string): this; backend(name: string): this; tag(...tags: string[]): this; meta(key: string, value: unknown): this; topology(fn: FragmentFn<TopologyBuilder>): this; workload(fn: FragmentFn<WorkloadBuilder>): this; policy(type: string, config?: JsonObject): this; policyCallback(id: string, callback: (task: unknown, candidateDeviceIds: string[], state: unknown, scores: Record<string, number>) => string | { deviceId: string }): this; metrics(fn: FragmentFn<MetricsBuilder>): this; use(fragment: FragmentFn<RunSpecBuilder>): this; validate(): ValidationResult; toSpec(): RunSpec; run(options?: RunOptions): RunResult; }
export interface SweepSpecBuilder { id(id: string): this; base(input: RunSpecLike): this; axis(name: string, path: string, values: unknown[]): this; use(fragment: FragmentFn<SweepSpecBuilder>): this; toSpec(): SweepSpec; expand(): SweepCase[]; run(options?: SweepOptions): SweepResult; }
export interface TopologyBuilder { device(id: string, type: string, config?: JsonObject): this; jsDevice(id: string, callback: (phase: "estimate", task: unknown, state: unknown, fallback: unknown) => unknown, config?: JsonObject): this; cpu(id: string, config?: { speed?: number; lanes?: number }): this; accelerator(id: string, config?: { speed?: number; bandwidthBytesPerNs?: number; setupNs?: number; lanes?: number }): this; bandwidthDevice(id: string, config: { speed: number; bandwidthBytesPerNs: number; setupNs?: number }): this; gpu(id: string, config?: JsonObject): this; appleMSeries(id: string, config?: JsonObject): this; nvidiaBlackwell(id: string, config?: JsonObject): this; disaggregatedMemory(id: string, config?: JsonObject): this; use(fragment: FragmentFn<TopologyBuilder>): this; }
export interface WorkloadBuilder { fixed(config: { count: number; interarrivalNs?: number }): this; poisson(config: { count: number; meanInterarrivalNs: number; seed?: number }): this; bursty(config: { bursts: number; burstSize: number; intraBurstInterarrivalNs?: number; gapNs: number }): this; trace(config: { arrivalsNs: number[] }): this; openLoop(config: { count: number; interarrivalNs: number }): this; closedLoop(config: { clients?: number; requestsPerClient?: number; requests?: number; thinkNs?: number }): this; type(kind: string, config?: JsonObject): this; stage(id: string, config: { computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[]; accessPattern?: string; stride?: number; divergenceFactor?: number; branchCount?: number; mathCycles?: number; memoryBytes?: number; config?: JsonObject }): this; use(fragment: FragmentFn<WorkloadBuilder>): this; }
export interface MetricsBuilder { metric(id: string, type?: string, config?: JsonObject): this; callback(id: string, callback: (events: Event[]) => unknown | { value: unknown; unit?: string }, config?: JsonObject): this; latencyP95(id?: string): this; requestCount(id?: string): this; tasksByDevice(id?: string): this; taskTimeByDevice(id?: string): this; deviceUtilization(id?: string): this; use(fragment: FragmentFn<MetricsBuilder>): this; }
export function runSpec(name: string): RunSpecBuilder;
export function sweepSpec(name: string): SweepSpecBuilder;
export function expandSweep(input: SweepSpec | SweepSpecBuilder): SweepCase[];
export function runSweep(input: SweepSpec | SweepSpecBuilder, options?: SweepOptions): SweepResult;
export function compareMetric(result: SweepResult, metricId: string, options?: { baselineCase?: string; lowerIsBetter?: boolean }): MetricComparison;
export function reduceValues(values: number[]): Record<string, number>;
export function validateRun(input: RunSpecLike): ValidationResult;
export function toSpec(input: RunSpecLike): RunSpec;
export function run(input: RunSpecLike, options?: RunOptions): RunResult;
export function manifest(input: RunSpecLike, result: RunResult, options?: ManifestOptions): RunManifest;
export function writeArtifacts(input: RunSpecLike, result: RunResult, options?: WriteArtifactsOptions): WriteResult;
export function configHash(input: RunSpecLike): string;
export function summarize(result: RunResult): string;
export function context(): RuntimeContext;
export function toYaml(value: unknown): string;
export function loadYaml(path: string): unknown;
export function writeYamlArtifact(type: string, value: unknown, options?: WriteYamlArtifactOptions): ArtifactRef;
export function registerSource(path: string): void;
export function registerCallbackSource(kind: "device" | "policy" | "metric", id: string, source: string): void;`
