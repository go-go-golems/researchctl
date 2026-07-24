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
export interface RuntimeContext { entry?: string; out?: string; events?: boolean; projectId?: string; runId?: string; strict?: boolean; }
export type FragmentFn<T = any> = (builder: T) => void | T;
export type RunSpecLike = RunSpec | RunSpecBuilder | { toSpec(): RunSpec };
export interface RunSpecBuilder { experiment(id: string): this; backend(name: string): this; tag(...tags: string[]): this; meta(key: string, value: unknown): this; topology(fn: FragmentFn<TopologyBuilder>): this; workload(fn: FragmentFn<WorkloadBuilder>): this; policy(type: string, config?: JsonObject): this; metrics(fn: FragmentFn<MetricsBuilder>): this; use(fragment: FragmentFn<RunSpecBuilder>): this; validate(): ValidationResult; toSpec(): RunSpec; }
export interface TopologyBuilder { device(id: string, type: string, config?: JsonObject): this; cpu(id: string, config?: { speed?: number; lanes?: number }): this; accelerator(id: string, config?: { speed?: number; bandwidthBytesPerNs?: number; setupNs?: number; lanes?: number }): this; bandwidthDevice(id: string, config: { speed: number; bandwidthBytesPerNs: number; setupNs?: number }): this; gpu(id: string, config?: JsonObject): this; appleMSeries(id: string, config?: JsonObject): this; nvidiaBlackwell(id: string, config?: JsonObject): this; disaggregatedMemory(id: string, config?: JsonObject): this; use(fragment: FragmentFn<TopologyBuilder>): this; }
export interface WorkloadBuilder { fixed(config: { count: number; interarrivalNs?: number }): this; poisson(config: { count: number; meanInterarrivalNs: number; seed?: number }): this; bursty(config: { bursts: number; burstSize: number; intraBurstInterarrivalNs?: number; gapNs: number }): this; trace(config: { arrivalsNs: number[] }): this; openLoop(config: { count: number; interarrivalNs: number }): this; closedLoop(config: { clients?: number; requestsPerClient?: number; requests?: number; thinkNs?: number }): this; type(kind: string, config?: JsonObject): this; stage(id: string, config: { computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[]; accessPattern?: string; stride?: number; divergenceFactor?: number; branchCount?: number; mathCycles?: number; memoryBytes?: number; config?: JsonObject }): this; use(fragment: FragmentFn<WorkloadBuilder>): this; }
export interface MetricsBuilder { metric(id: string, type?: string, config?: JsonObject): this; latencyP95(id?: string): this; requestCount(id?: string): this; tasksByDevice(id?: string): this; taskTimeByDevice(id?: string): this; deviceUtilization(id?: string): this; use(fragment: FragmentFn<MetricsBuilder>): this; }
export function runSpec(name: string): RunSpecBuilder;
export function validateRun(input: RunSpecLike): ValidationResult;
export function toSpec(input: RunSpecLike): RunSpec;
export function configHash(input: RunSpecLike): string;
export function context(): RuntimeContext;
export function toYaml(value: unknown): string;
export function loadYaml(path: string): unknown;
export function registerSource(path: string): void;`
