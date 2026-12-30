<script lang="ts">
 let {name,size=20}: {name:string;size?:number}=$props();
 const paths:Record<string,string>={
 overview:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
 engine:'M3 10v6m0-3h3m1-5h3V6h5v2h2v3h2l2-2h1v10h-1l-2-2h-2v2h-6l-3-3H6V8zM10 3h5m-2.5 0v3',
 abs:'M5 5a10 10 0 0 0 0 14M19 5a10 10 0 0 1 0 14M12 5a7 7 0 1 1 0 14 7 7 0 0 1 0-14Zm0 4v4m0 2.5v.1',
 suspension:'M6 3h12M12 3v3m-6 3 12-3m-12 7 12-3m-12 7 12-3m-6 2v5m-6 0h12',
 body:'M4 11l2-6h12l2 6M3 11h18v7H3zM5 18v2m14-2v2M6 14h2m8 0h2',
 door:'M4 21V10l7-7h9v18zM4 11h16m-6 4h3',
 airbag:'M18 4a2 2 0 1 1 0 4 2 2 0 0 1 0-4ZM18 10l-2 7H8l-3 4m15-9-2 8h-8M7 4a4 4 0 1 1 0 8 4 4 0 0 1 0-8Z',
 forward:'m9 5 7 7-7 7',scan:'M3 8V4h5m8 0h5v4m0 8v4h-5m-8 0H3v-4m1-4h5l2-4 3 8 2-4h4',
 system:'M3 4h18v13H3zM8 21h8m-4-4v4',
 dark:'M20.5 14.5A9 9 0 0 1 9.5 3.5a9 9 0 1 0 11 11Z',
 light:'M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0ZM12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5',
 diagnostics:'M7 3h10v5H7zM5 5H3v16h18V5h-2M6 14h3l2-4 2 8 2-4h3',back:'M19 12H5m5-5-5 5 5 5',bluetooth:'M7 7 17 17l-5 5V2l5 5L7 17',settings:'M4 7h16M4 17h16M8 4v6m8 4v6',record:'M20 12a8 8 0 1 1-16 0 8 8 0 0 1 16 0',play:'m9 5 11 7-11 7V5Z',stop:'M6 6h12v12H6z',pause:'M8 5v14M16 5v14',folder:'M3 7h7l2 2h9v10H3V7Zm0 0V5h7l2 2',save:'M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5',refresh:'M20 7v5h-5M4 17v-5h5M6 7a7 7 0 0 1 12-2l2 2M4 17l2 2a7 7 0 0 0 12-2',plug:'M8 2v5m8-5v5M6 7h12v3a6 6 0 0 1-12 0V7Zm6 9v6',chevron:'m6 9 6 6 6-6',close:'m6 6 12 12M6 18 18 6',check:'m5 12 4 4L19 6',chart:'M3 18V4m0 14h18M5 14l5-6 4 3 6-7',clock:'M12 8v4l3 2M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0',fuel:'M4 21V5a2 2 0 0 1 2-2h7a2 2 0 0 1 2 2v16M3 21h13M4 11h11m0-3h2l3 3v7a1.5 1.5 0 0 0 3 0V9l-3-3',bolt:'m13 2-9 12h7l-1 8 10-12h-7l0-8',arrow:'M5 12h14m-5-5 5 5-5 5',alert:'m12 3 10 18H2L12 3Zm0 6v5m0 3h.01',more:'M5 12h.01M12 12h.01M19 12h.01'};
</script>
<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={paths[name]??paths.chart}/></svg>
