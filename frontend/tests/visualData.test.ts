import {describe,it,expect} from 'vitest';
import {completionBuckets,faultMarkers} from '../src/visualData';
import type {Call,SimEvent} from '../src/types';
const call=(end_ms:number,extra:Partial<Call>={}):Call=>({id:'c',request_id:'r',service_id:'gateway',status:'COMPLETED',arrival_ms:0,end_ms,...extra});
const event=(id:number,type:string,time_ms:number):SimEvent=>({id,type,time_ms,service_id:'payment'});
describe('dashboard visual data',()=>{
  it('counts only successful root calls and includes the horizon endpoint',()=>{
    expect(completionBuckets([call(0),call(49),call(50),call(100),call(20,{parent_id:'root'}),call(30,{status:'FAILED'}),call(101)],100,2)).toEqual([2,2]);
  });
  it('handles missing duration and zero successful calls without invented values',()=>{
    expect(completionBuckets([],0)).toEqual([]);expect(completionBuckets([],100,3)).toEqual([0,0,0]);
  });
  it('preserves same-time fault order and maps to event-step cursors',()=>{
    const events=[event(1,'REQUEST_ARRIVED',0),event(2,'SERVICE_FAILED',10),event(3,'SERVICE_RECOVERED',10),event(4,'LATENCY_STARTED',15)];
    expect(faultMarkers(events).map(m=>m.cursor)).toEqual([2,3,4]);
    expect(faultMarkers([])).toEqual([]);
  });
});
