export type Job={state:'idle'|'running'|'done'|'failed';action?:string|null;message:string;id?:string};
export type Entry={id:string;recorded_at:string;archived_at:string;trace_count:number;span_count:number;has_comparison:boolean};
export type Metrics={requests:number;successful:number;failed:number;success_rate:number;p95_success_ms:number|null;successful_per_second:number};
export type RequestRow={id:number;trace_id:string;status:number;success:boolean;latency_ms:number;payment_attempts:number|null};
export type Real={recorded_at:string;cases:{case:string;metrics:Metrics;requests:RequestRow[]}[]};
export type Analysis={schema_version:number;trace_count:number;span_count:number;cases:{case:string;metrics:Metrics;requests:number;spans:number;failed_payment_attempts:number;extra_attempts:number;p95_payment_call_ms:number|null;p95_payment_server_ms:number|null;sample_trace:string}[];findings:{case:string;finding:string;trace:string}[]};
export type Comparison={notes:string[];comparisons:{case:string;simulation_id:number;real:Metrics;simulation:Metrics;success_delta_percentage_points:number;p95_delta_ms:number|null}[]};
export type Span={traceID:string;spanID:string;processID:string;operationName:string;duration:number;startTime?:number;references?:{refType:string;spanID:string}[];tags?:{key:string;value:unknown}[]};
export type TraceData={trace:{spans:Span[];processes:Record<string,{serviceName:string}>};logs:{trace_id:string;span_id:string;service:string;operation:string;outcome:string;duration_ms:number;parent_span_id?:string}[]};
export type Monitors=Record<'grafana'|'prometheus'|'jaeger',{reachable:boolean;healthy?:boolean;version?:string;services?:string[];targets?:{instance:string;up:boolean}[];operations?:Record<string,number|null>;p95_seconds?:Record<string,number|null>}>;
export async function labRequest<T>(path:string,method:'GET'|'POST'='GET'):Promise<T>{
 const response=await fetch(`/api/v1/lab/${path}`,{method,headers:method==='POST'?{'X-FailureVerse-Local':'1'}:{},cache:'no-store',signal:AbortSignal.timeout(20000)});
 const data=await response.json();
 if(!response.ok)throw new Error(typeof data.error==='string'?data.error:`HTTP ${response.status}`);
 return data as T;
}
export const numberText=(n:number|null|undefined,unit='')=>n==null?'—':`${n.toFixed(2)}${unit}`;
export const pct=(n:number|null|undefined)=>n==null?'—':`${(100*n).toFixed(1)}%`;
export function treeRows(spans:Span[]){
 const children=new Map<string,Span[]>();const ids=new Set(spans.map(s=>s.spanID));
 for(const s of spans){const p=s.references?.find(r=>r.refType==='CHILD_OF')?.spanID??'';const key=ids.has(p)?p:'';children.set(key,[...(children.get(key)??[]),s]);}
 const result:{span:Span;depth:number}[]=[];const visited=new Set<string>();
 function visit(s:Span,depth:number){if(visited.has(s.spanID))return;visited.add(s.spanID);result.push({span:s,depth});for(const c of children.get(s.spanID)??[])visit(c,depth+1);}
 for(const s of children.get('')??[])visit(s,0);for(const s of spans)visit(s,0);return result;
}
