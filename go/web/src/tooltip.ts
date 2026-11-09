// Coordinates are relative to the chart host, not uPlot's inner plot area.
export function tooltipPosition(anchor:{x:number;y:number},host:{left:number;top:number;width:number;height:number},viewport:{width:number;height:number},size:{width:number;height:number}) {
 const margin=8,gap=12;
 const minLeft=Math.max(0,margin-host.left);
 const right=Math.min(host.width,viewport.width-margin-host.left);
 const width=Math.max(0,Math.min(size.width,right-minLeft));
 const maxLeft=Math.max(minLeft,right-width);
 const before=anchor.x-width-gap,after=anchor.x+gap;
 const left=before>=minLeft?before:after<=maxLeft?after:before;
 const viewportTop=margin-host.top,viewportBottom=viewport.height-margin-host.top-size.height;
 // Keep the tooltip inside the chart when it fits; otherwise use viewport bounds.
 const minTop=size.height<=host.height?Math.max(0,viewportTop):viewportTop;
 const maxTop=size.height<=host.height?Math.min(host.height-size.height,viewportBottom):viewportBottom;
 return {left:Math.max(minLeft,Math.min(maxLeft,left)),top:Math.max(minTop,Math.min(Math.max(minTop,maxTop),anchor.y-size.height/2)),width};
}
