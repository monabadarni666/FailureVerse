import type {RunDetail} from './types';
export function exportReport(d:RunDetail){const url=URL.createObjectURL(new Blob([JSON.stringify({run:d.run,metrics:d.report,result:d.result,events:d.events},null,2)],{type:'application/json'}));const a=document.createElement('a');a.href=url;a.download=`failureverse-run-${d.run.id}.json`;a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}
