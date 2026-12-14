import {ShieldCheck,TriangleAlert,Layers,Timer} from 'lucide-react';
import type {Report,RunDetail,Run,Scenario} from './types';
import {percent,format} from './domain';
import {Empty} from './ui';
import {completionBuckets} from './visualData';

function Gauge({value}:{value:number|null|undefined}){
  if(value==null)return null;
  return <div className="kpi-gauge" aria-hidden="true"><span style={{width:`${Math.max(0,Math.min(1,value))*100}%`}}/></div>;
}
function Spark({detail}:{detail:RunDetail}){
  const bins=completionBuckets(detail.result.calls??[],detail.report.duration_ms);
  const max=Math.max(1,...bins);
  return bins.length?<svg className="kpi-spark" viewBox="0 0 128 24" role="img" aria-label="Successful root calls by virtual-time bucket">{bins.map((n,i)=><rect key={i} x={i*8} y={24-n/max*23} width={5} height={n/max*23} rx={2} fill="currentColor"/>)}</svg>:null;
}
export function KPIs({report,detail}:{report?:Report;detail?:RunDetail}){
  const b=report?.business;
  const data=[{name:'Success rate',value:percent(b?.success_rate),detail:'Of terminal business requests',icon:ShieldCheck,tone:'green'},{name:'Error rate',value:percent(b?.error_rate),detail:'Of terminal business requests',icon:TriangleAlert,tone:'red'},{name:'Throughput',value:format(b?.successful_per_second,' req/s'),detail:'Successful requests / virtual second',icon:Layers,tone:'blue'},{name:'P95 latency',value:format(b?.successful_latency.p95_ms,' ms'),detail:'Successful business requests',icon:Timer,tone:'violet'}];
  return <div className="kpis">{data.map(({name,value,detail:caption,icon:Icon,tone})=><div className={`kpi ${tone}`} key={name}><div className="kpi-icon"><Icon size={25}/></div><div className="kpi-content"><span>{name}</span><strong>{value}</strong><small>{caption}</small>{tone==='green'?<Gauge value={b?.success_rate}/>:tone==='red'?<Gauge value={b?.error_rate}/>:tone==='blue'&&detail?<Spark detail={detail}/>:tone==='violet'&&b?.successful_latency.p95_ms!=null?<small className="quantiles">P50 {format(b.successful_latency.p50_ms,' ms')} · P99 {format(b.successful_latency.p99_ms,' ms')}</small>:null}</div></div>)}</div>;
}
export function HistoryTable({runs,scenarios,onOpen}:{runs:Run[];scenarios:Scenario[];onOpen:(id:number)=>void}){return runs.length?<div className="table-wrap"><table><thead><tr><th>Run</th><th>Scenario</th><th>Seed</th><th>Created</th><th>Result</th></tr></thead><tbody>{[...runs].reverse().map(r=><tr key={r.id}><td>#{r.id}</td><td>{scenarios.find(s=>s.id===r.scenario_id)?.name??`#${r.scenario_id}`}</td><td>{r.seed}</td><td>{new Date(r.created_at).toLocaleString()}</td><td><button onClick={()=>onOpen(r.id)}>View report</button></td></tr>)}</tbody></table></div>:<Empty>No stored simulations yet. Create a project and run a scenario.</Empty>;}
