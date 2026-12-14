import type {Report, Run} from './types';
export type Kind='capacity'|'queue'|'timeout'|'retry'|'circuit'|'rate'|'replica'|'outage';
export type Change={kind:Kind;target:string;value?:number};
export type Finding={id:string;severity:'high'|'medium';title:string;evidence:string;tradeoff:string;change:Change};
export type Risk={service:string;callers:string[];upstream:string[];entries:string[];replica_protected:boolean;candidate:boolean;p95_ms:number|null;utilization:number|null;error_rate:number|null;throughput:number|null;availability:number|null;queue_rejected:number;peak_queue:number};
export type Analysis={run_id:number;seed:number;risks:Risk[];findings:Finding[]};
export type Evaluation={run_id:number;seed:number;change:Change;baseline:Report;variant:Report;configuration:Run['configuration'];persisted:false};
export type LabFinding={title:string;evidence:string;recommendation:string};
export const kinds:Record<Kind,string>={capacity:'Change compute capacity',queue:'Change queue size',timeout:'Change deadline (ms)',retry:'Enable bounded retry',circuit:'Enable circuit breaker',rate:'Limit admissions / 100 ms',replica:'Add independent leaf replica',outage:'Inject virtual outage (middle third)'};
export const requiresValue=(k:Kind)=>['capacity','queue','timeout','rate'].includes(k);
export function validChange(c:Change){if(!c.target||!Object.hasOwn(kinds,c.kind))return false;if(!requiresValue(c.kind))return true;const v=c.value;const [min,max]=c.kind==='capacity'?[1,1000]:c.kind==='queue'?[0,1000]:c.kind==='rate'?[1,10000]:[0,86400000];return v!==undefined&&Number.isSafeInteger(v)&&v>=min&&v<=max;}
export function delta(a:number|null|undefined,b:number|null|undefined){return a==null||b==null?null:b-a;}
export function describe(c:Change){return `${kinds[c.kind]} · ${c.target}${requiresValue(c.kind)?` → ${c.value}`:''}`;}
// Project a local Phase 10 report to the narrow, strictly decoded backend contract.
export function projectLab(input:unknown){if(!input||typeof input!=='object')throw new Error('Expected a JSON object');const x=input as Record<string,unknown>;if(!Array.isArray(x.cases)||x.cases.length!==4)throw new Error('Expected four Phase 10 cases');return {schema_version:x.schema_version,trace_count:x.trace_count,span_count:x.span_count,cases:x.cases.map((c:Record<string,unknown>)=>{if(!c||typeof c!=='object'||!c.metrics||typeof c.metrics!=='object')throw new Error('Invalid lab case');const m=c.metrics as Record<string,unknown>;return {case:c.case,requests:c.requests,spans:c.spans,failed_payment_attempts:c.failed_payment_attempts,extra_attempts:c.extra_attempts,p95_payment_call_ms:c.p95_payment_call_ms,p95_payment_server_ms:c.p95_payment_server_ms,metrics:{success_rate:m.success_rate,p95_success_ms:m.p95_success_ms}};})};}
