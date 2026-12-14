import {describe,it,expect} from 'vitest';
import {makeService,validateGraph,connect,percent,faultPayload,validateScenario,replay,activeLink} from '../src/domain';
import type {SimEvent,ScenarioInput,Call} from '../src/types';
const graph=[makeService('gateway'),makeService('payment')];
const evt=(id:number,type:string,service_id='payment',call_id?:string):SimEvent=>({id,type,service_id,call_id,time_ms:id});
const scenario:ScenarioInput={project_id:1,name:'test',horizon_ms:1000,max_events:100,configuration:{workload:{entry_service:'gateway',count:10,start_ms:0,interval_ms:20},faults:[],traffic_spikes:[],replica_groups:[]}};
describe('domain',()=>{
 it('accepts DAG and rejects cycles',()=>{const linked=connect(graph,'gateway','payment');expect(validateGraph(linked)).toBeNull();expect(()=>connect(linked,'payment','gateway')).toThrow(/cycles/);});
 it('rejects invalid services and duplicate links',()=>{expect(validateGraph([{...graph[0],capacity:0}])).not.toBeNull();expect(validateGraph([graph[0],graph[0]])).not.toBeNull();expect(()=>connect(connect(graph,'gateway','payment'),'gateway','payment')).toThrow(/Duplicate/);});
 it('preserves null metrics',()=>{expect(percent(null)).toBe('—');expect(percent(0)).toBe('0%');expect(percent(.5)).toBe('50%');});
 it('strips irrelevant fault parameters',()=>{expect(faultPayload({service_id:'payment',kind:'OUTAGE',start_ms:10,duration_ms:50,failure_bps:100,extra_latency_ms:100})).toEqual({service_id:'payment',kind:'OUTAGE',start_ms:10,duration_ms:50});});
 it('validates workloads and replica groups',()=>{expect(validateScenario(scenario,graph)).toBeNull();expect(validateScenario({...scenario,configuration:{...scenario.configuration,replica_groups:[{primary:'gateway',replicas:['gateway']}]}},graph)).toMatch(/distinct/);expect(validateScenario({...scenario,configuration:{...scenario.configuration,workload:{...scenario.configuration.workload,count:1001}}},graph)).not.toBeNull();});
 it('replays actual events in stable order and supports rewind',()=>{const e=[evt(1,'SERVICE_FAILED'),evt(2,'SERVICE_RECOVERED'),evt(3,'REQUEST_QUEUED','payment','c1'),evt(4,'REQUEST_STARTED','payment','c1'),evt(5,'REQUEST_COMPLETED','payment','c1')];expect(replay(graph,e,1).payment.outage).toBe(true);expect(replay(graph,e,3).payment.queued).toBe(1);expect(replay(graph,e,4).payment).toMatchObject({outage:false,queued:0,active:1});expect(replay(graph,e,5).payment.active).toBe(0);expect(replay(graph,e,0).payment.outage).toBe(false);});
 it('traces actual parent-to-child request arrival',()=>{const root:Call={id:'a',request_id:'r',service_id:'gateway',status:'COMPLETED',arrival_ms:0};const child:Call={id:'b',parent_id:'a',request_id:'r',service_id:'payment',status:'COMPLETED',arrival_ms:1};expect(activeLink(evt(1,'REQUEST_ARRIVED','payment','b'),[root,child])).toEqual({source:'gateway',target:'payment',logical:'payment'});});
});
