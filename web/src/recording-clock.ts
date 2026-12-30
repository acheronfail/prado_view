// Engine polling can pause for a controller scan while the recording stays open.
// Recompute from the file's start time so a delayed tick never accumulates drift.
export function startRecordingClock(startMs:number,show:(seconds:number)=>void){
 let timer:ReturnType<typeof setTimeout>;
 function tick(){
  const elapsed=Math.max(0,Date.now()-startMs);
  show(Math.floor(elapsed/1000));
  timer=setTimeout(tick,1000-elapsed%1000);
 }
 tick();
 return ()=>clearTimeout(timer);
}
