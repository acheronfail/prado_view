import {getContext,onMount} from 'svelte';
export type SectionEditor={start:()=>void;cancel:()=>void;review:()=>Promise<unknown>;changed:()=>boolean;valid?:()=>boolean;enabled?:()=>boolean;priority?:number};
export type SectionEditorContext={register:(editor:SectionEditor)=>()=>void};
export const sectionEditorKey=Symbol('configuration section editor');
// A card owns the edit/review lifecycle; individual forms keep their established
// validation and staging callbacks. Standalone map editors retain their own frame.
export function useSectionEditor(editor:SectionEditor):boolean{
 const context=getContext<SectionEditorContext|undefined>(sectionEditorKey);
 if(!context)return false;
 onMount(()=>context.register(editor));return true;
}
