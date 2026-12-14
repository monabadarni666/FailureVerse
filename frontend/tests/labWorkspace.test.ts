import {describe,it,expect} from 'vitest';
import {treeRows,numberText,pct} from '../src/labWorkspace';
import type {Span} from '../src/labWorkspace';
const span=(id:string,parent?:string):Span=>({traceID:'a',spanID:id,processID:'p',operationName:id,duration:100,startTime:0,references:parent?[{refType:'CHILD_OF',spanID:parent}]:[]});
describe('local lab display',()=>{
 it('orders child spans beneath parent even when input is reversed',()=>expect(treeRows([span('c','b'),span('b','a'),span('a')]).map(x=>[x.span.spanID,x.depth])).toEqual([['a',0],['b',1],['c',2]]));
 it('does not loop for cyclic input',()=>expect(treeRows([span('a','b'),span('b','a')])).toHaveLength(2));
 it('preserves zero values and missing values',()=>{expect(numberText(0,' ms')).toBe('0.00 ms');expect(pct(0)).toBe('0.0%');expect(pct(null)).toBe('—');});
});
