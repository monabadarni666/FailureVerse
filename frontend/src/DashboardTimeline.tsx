import {Play,ArrowUpRight} from 'lucide-react';
import type {RunDetail} from './types';
import {faultMarkers} from './visualData';
import {Panel} from './ui';
export function DashboardTimeline({detail,onReplay}:{detail:RunDetail;onReplay:(cursor:number)=>void}){
  const markers=faultMarkers(detail.events);
  const duration=detail.result.final_time_ms;
  return <Panel title="Simulation event timeline" subtitle="Stored events · virtual time · select a fault marker to replay that step."><div className="timeline-summary"><button className="primary" onClick={()=>onReplay(0)}><Play size={16}/> Replay</button><span className="clock">{duration.toLocaleString('en-US')} ms</span><span>{detail.events.length} events</span></div><div className="timeline-track" aria-hidden="true">{markers.map(({event,cursor})=><span key={cursor} className={event.type==='SERVICE_RECOVERED'||event.type.endsWith('_ENDED')?'recover':'fault'} style={{left:`${duration>0?Math.min(100,Math.max(0,event.time_ms/duration*100)):0}%`}}/>)}</div><div className="timeline-labels"><small>0 ms</small><small>{duration} ms</small></div><div className="marker-list">{markers.length?markers.map(({event,cursor})=><button key={cursor} className="marker" onClick={()=>onReplay(cursor)}><span className={`marker-dot ${event.type==='SERVICE_RECOVERED'||event.type.endsWith('_ENDED')?'recover':'fault'}`}/>{event.time_ms} ms · {event.service_id} · {event.type.replaceAll('_',' ').toLowerCase()} <ArrowUpRight size={13}/></button>):<small>No recorded fault transitions in this run.</small>}</div></Panel>;
}
