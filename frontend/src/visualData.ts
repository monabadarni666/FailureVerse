import type {Call,SimEvent} from './types';

// Each sample is a count of successful root calls ending in that virtual-time bucket.
export function completionBuckets(calls:Call[],duration:number,bucketCount=16):number[]{
  if(!Number.isFinite(duration)||duration<=0||!Number.isInteger(bucketCount)||bucketCount<1||bucketCount>1000)return [];
  const bins=Array<number>(bucketCount).fill(0);
  for(const c of calls){
    if(c.parent_id||c.status!=='COMPLETED'||c.end_ms==null||!Number.isFinite(c.end_ms)||c.end_ms<0||c.end_ms>duration)continue;
    bins[Math.min(bucketCount-1,Math.floor(c.end_ms/duration*bucketCount))]++;
  }
  return bins;
}
const controlTypes=new Set(['SERVICE_FAILED','SERVICE_RECOVERED','LATENCY_STARTED','LATENCY_ENDED','PARTIAL_FAILURE_STARTED','PARTIAL_FAILURE_ENDED']);
export function faultMarkers(events:SimEvent[]){
  return events.flatMap((event,index)=>controlTypes.has(event.type)?[{event,cursor:index+1}]:[]);
}
