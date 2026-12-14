import type {Project,ProjectInput,Scenario,ScenarioInput,Run,Report,SimEvent,Result,RunDetail} from './types';
export class APIError extends Error {constructor(public status:number,message:string){super(message);this.name='APIError';}}
export async function request<T>(path:string,body?:unknown):Promise<T>{
 const res=await fetch(path,{method:body===undefined?'GET':'POST',headers:body===undefined?undefined:{'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(65000)});
 const data=await res.json().catch(()=>null);
 if(!res.ok)throw new APIError(res.status,data?.error??`HTTP ${res.status}`);
 if(data===null)throw new Error('Invalid JSON response from local API');
 return data as T;
}
export async function all<T extends {id:number}>(resource:string):Promise<T[]>{
 let after=0;const rows:T[]=[];
 for(;;){const batch=await request<T[]>(`/api/v1/${resource}?after_id=${after}&limit=50`);if(!Array.isArray(batch))throw new Error('Invalid list response');rows.push(...batch);if(batch.length<50)return rows;const next=batch[batch.length-1].id;if(next<=after)throw new Error('Pagination did not advance');after=next;}
}
export const api={health:()=>request<{status:string;database:string}>('/health'),projects:()=>all<Project>('projects'),scenarios:()=>all<Scenario>('scenarios'),runs:()=>all<Run>('simulations'),createProject:(body:ProjectInput)=>request<Project>('/api/v1/projects',body),createScenario:(body:ScenarioInput)=>request<Scenario>('/api/v1/scenarios',body),execute:(scenario_id:number,seed:number)=>request<Run>('/api/v1/simulations',{scenario_id,seed}),detail:async(id:number):Promise<RunDetail>=>{const base=`/api/v1/simulations/${id}`;const [run,report,events,result]=await Promise.all([request<Run>(base),request<Report>(`${base}/metrics`),request<SimEvent[]>(`${base}/events`),request<Result>(`${base}/result`)]);return {run,report,events,result};}};
