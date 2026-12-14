import type {ReactNode} from 'react';
export function Panel({title,subtitle,children,className=''}:{title:string;subtitle?:string;children:ReactNode;className?:string}){return <section className={`panel ${className}`}><div className="panel-heading"><h2>{title}</h2>{subtitle&&<p>{subtitle}</p>}</div>{children}</section>;}
export function Field({label,children}:{label:string;children:ReactNode}){return <label className="field"><span>{label}</span>{children}</label>;}
export function Num({label,value,onChange,min=0,max=86400000}:{label:string;value:number;onChange:(v:number)=>void;min?:number;max?:number}){return <Field label={label}><input type="number" min={min} max={max} step={1} value={Number.isFinite(value)?value:''} onChange={e=>onChange(e.target.valueAsNumber)}/></Field>;}
export function Empty({children}:{children:ReactNode}){return <div className="empty">{children}</div>;}
export function ErrorMessage({error}:{error:string}){return error?<div role="alert" className="error">{error}</div>:null;}
export function errorText(e:unknown){return e instanceof Error?e.message:String(e);}
