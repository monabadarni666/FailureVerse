import {describe,it,expect,vi,afterEach} from 'vitest';
import {api,all,request} from '../src/api';
afterEach(()=>vi.unstubAllGlobals());
const json=(v:unknown,status=200)=>new Response(JSON.stringify(v),{status,headers:{'Content-Type':'application/json'}});
describe('API',()=>{
 it('uses cursor pagination and no invented envelope',async()=>{const f=vi.fn().mockResolvedValueOnce(json(Array.from({length:50},(_,i)=>({id:i+1})))).mockResolvedValueOnce(json([{id:51}]));vi.stubGlobal('fetch',f);expect(await all('projects')).toHaveLength(51);expect(f.mock.calls[1][0]).toBe('/api/v1/projects?after_id=50&limit=50');});
 it('sends exact run payload',async()=>{const f=vi.fn().mockResolvedValue(json({id:12},201));vi.stubGlobal('fetch',f);await api.execute(7,42);expect(f.mock.calls[0][0]).toBe('/api/v1/simulations');expect(JSON.parse(f.mock.calls[0][1].body)).toEqual({scenario_id:7,seed:42});});
 it('propagates backend errors',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(json({error:'simulation capacity busy'},429)));await expect(request('/api/v1/simulations',{})).rejects.toMatchObject({status:429,message:'simulation capacity busy'});});
 it('loads metrics, events and result endpoints',async()=>{const f=vi.fn().mockImplementation(async()=>json({}));vi.stubGlobal('fetch',f);await api.detail(12);expect(f.mock.calls.map(c=>c[0])).toEqual(['/api/v1/simulations/12','/api/v1/simulations/12/metrics','/api/v1/simulations/12/events','/api/v1/simulations/12/result']);});
});
