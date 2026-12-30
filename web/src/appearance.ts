import {derived,readable,writable} from 'svelte/store';
import {api} from './api.ts';

export const choices=['system','light','dark'] as const;
type Appearance=typeof choices[number];
const root=document.documentElement;
const initial=choices.find(mode=>mode===root.dataset.appearance)??'system';
export const appearance=writable<Appearance>(initial);
const media=window.matchMedia('(prefers-color-scheme: dark)');
const systemDark=readable(media.matches,set=>{
 const update=()=>set(media.matches);
 media.addEventListener('change',update);
 return ()=>media.removeEventListener('change',update);
});
export const dark=derived([appearance,systemDark],([mode,system])=>mode==='system'?system:mode==='dark');
dark.subscribe(active=>root.dataset.theme=active?'dark':'light');

export const saveFailed=writable(false);
let pending=Promise.resolve();
export function chooseAppearance(mode:Appearance){
 root.dataset.appearance=mode;
 appearance.set(mode);
 saveFailed.set(false);
 pending=pending.then(()=>api('appearance',mode)).then(()=>saveFailed.set(false),()=>saveFailed.set(true));
 return pending;
}

// Canvas and DOM swatches share the same signal colours. uPlot needs
// concrete colours for canvas strokes, not CSS custom properties.
const night:Record<string,string>={
 '#214d94':'#91b0ff','#287bc1':'#5bc5fc','#168d9e':'#40d5d2','#4f66bc':'#b6a2ff','#536e83':'#b7ccdb',
 '#93431d':'#ff8667','#c26b19':'#ffad59','#aa8b1a':'#e7da68','#ae6049':'#f899aa','#7c5835':'#d3ad88',
 '#b34372':'#fc93c5','#3976d2':'#78adff','#19748a':'#73dbf0','#0d8c84':'#66d9cb',
 '#12856b':'#63dfb7','#6454a4':'#b6a2ff','#d38819':'#ffc064','#667788':'#aabcca',
 // Gas, petrol and switching bands
 '#0b684f':'#90efd0','#b5e4d3':'#195044','#50418d':'#dfd6ff','#dcd2f7':'#403765',
 '#8a4b06':'#ffce87','#f9dfac':'#5b4020',
};
export const signalColor=derived(dark,isDark=>(color:string)=>isDark?night[color]??color:color);
