import {describe,it,expect} from 'vitest';
import {validChange,delta,projectLab,describe as describeChange} from '../src/intelligence';
describe('intelligence UI contract',()=>{
 it('validates explicit bounded changes',()=>{expect(validChange({kind:'capacity',target:'payment',value:1001})).toBe(false);expect(validChange({kind:'capacity',target:'payment',value:4})).toBe(true);expect(validChange({kind:'queue',target:'payment',value:0})).toBe(true);expect(validChange({kind:'retry',target:'gateway'})).toBe(true);expect(validChange({kind:'outage',target:''})).toBe(false);});
 it('retains missing metric semantics',()=>{expect(delta(null,5)).toBeNull();expect(delta(2,5)).toBe(3);expect(delta(5,2)).toBe(-3);});
 it('projects only recognized lab fields',()=>{const c={case:'baseline',requests:24,spans:144,failed_payment_attempts:0,extra_attempts:0,p95_payment_call_ms:20,p95_payment_server_ms:10,metrics:{success_rate:1,p95_success_ms:50,extra:'omit'},extra:'omit'};const result=projectLab({schema_version:1,trace_count:96,span_count:576,cases:[c,c,c,c],prometheus:{secret:'omit'}});expect(result.cases[0].metrics).toEqual({success_rate:1,p95_success_ms:50});expect(result).not.toHaveProperty('prometheus');expect(()=>projectLab({cases:[]})).toThrow();});
 it('labels actual change rather than predicted gain',()=>{expect(describeChange({kind:'capacity',target:'payment',value:8})).toContain('payment → 8');});
});
