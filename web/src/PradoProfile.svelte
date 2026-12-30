<!-- The 120's five-door profile, factory rails and rear spare. -->
<svg class="profile" viewBox="0 0 494 155" aria-hidden="true" fill="none">
 <defs>
  <pattern id="grid" width="19" height="19" patternUnits="userSpaceOnUse">
   <path d="M19 0H0V19" stroke="currentColor" opacity=".24"/>
  </pattern>
  <linearGradient id="fade">
   <stop stop-color="white" stop-opacity="0"/>
   <stop offset=".32" stop-color="white"/>
   <stop offset=".82" stop-color="white"/>
   <stop offset="1" stop-color="white" stop-opacity="0"/>
  </linearGradient>
  <mask id="field"><rect width="494" height="155" fill="url(#fade)"/></mask>
  <linearGradient id="alloy" x2="0" y2="1">
   <stop stop-color="#fafcfd"/><stop offset=".35" stop-color="#cbd5db"/>
   <stop offset=".5" stop-color="#f8fbfc"/><stop offset=".84" stop-color="#a4b3bd"/><stop offset="1" stop-color="#768997"/>
  </linearGradient>
  <linearGradient id="glass" x2=".15" y2="1">
   <stop stop-color="#192d3a"/><stop offset="1" stop-color="#405766"/>
  </linearGradient>
  <g id="wheel">
   <circle r="25" fill="#182631" stroke="#435765"/>
   <circle r="22" stroke="#435765" stroke-width="1.5" stroke-dasharray="2 1"/>
   <circle r="16.5" fill="#263744" stroke="#b5c5ce" stroke-width="2"/>
   {#each [0,60,120,180,240,300] as deg}
    <path transform={'rotate('+deg+')'} d="M-4 -4L-3 -16H3L4 -4Z" fill="url(#alloy)"/>
   {/each}
   <circle r="6" fill="#758b98" stroke="#e2ebef"/><circle r="3" fill="#c4d2da"/>
  </g>
 </defs>
 <g mask="url(#field)" stroke="currentColor">
  <path stroke="none" fill="url(#grid)" d="M0 9H494V145H0z"/>
  <path d="M0 139H494M185 82V152M353 82V152M102 24H458" opacity=".42"/>
  <path d="M79 20v8m-4-4h8m342-4v8m-4-4h8M75 139h8m-4-4v8m346-8v8m-4-4h8"/>
 </g>
 <ellipse cx="265" cy="139" rx="158" ry="3.5" fill="#0c2030" opacity=".18"/>
 <g stroke="#263843" stroke-width="1.4" stroke-linejoin="round">
  <path fill="#293946" d="M135 83H392V106L337 115H166L135 109Z"/>
  <path fill="#394c57" d="M144 31Q149 23 158 23H241Q252 23 258 31H247L241 27H205V31H198V27H158L154 31Z"/>
  <path fill="#273947" d="M125 57L114 58Q110 58 109 64L106 93Q106 98 112 99L126 100Z"/>
  <path stroke="#71828d" stroke-width="5" d="M116 61L113 96"/>
  <path fill="url(#alloy)" d="M119 97L121 60L137 35Q140 31 146 30Q197 26 257 30Q272 30 284 38L322 66Q365 70 391 78L401 87L404 106L395 110L382 110Q376 84 354 84Q328 84 324 111H214Q209 84 186 84Q162 84 156 110L126 107Q116 105 119 97Z"/>
  <path fill="url(#glass)" d="M134 55L145 37Q191 32 254 35Q267 35 278 42L311 66L157 65Q147 65 134 55Z"/>
  <path stroke="#182833" stroke-width="5" d="M190 34L184 65M242 34L241 66"/>
  <path stroke="#dce8eb" opacity=".38" d="M168 37L145 61M175 36L149 63M226 36L200 65M269 39L246 64"/>
  <path stroke="#586975" stroke-width="1" d="M187 66L185 82M241 65L240 107M310 67L315 103L309 107H216M132 75L320 74L387 79M223 92H313"/>
  <path stroke="#f2f8fa" d="M191 76L321 75M220 94H311"/>
  <path d="M195 72h13m43 0h13" stroke-linecap="round" stroke-width="3" stroke="#607581"/>
  <path fill="#c0ced5" d="M292 62Q292 55 303 56Q310 56 309 65H297L293 68Z"/>
  <path fill="#b9c9d2" d="M144 110L153 92Q158 81 170 81H198Q209 82 216 97L221 109H212Q207 87 185 87Q163 87 157 111ZM317 109L324 92Q330 82 340 82H365Q378 82 383 95L388 110H380Q374 87 353 87Q331 87 326 110Z"/>
  <path fill="#a7bac4" d="M116 91L151 93L144 110L116 106ZM382 94H407V108L387 111Z"/>
  <path fill="#b4554b" d="M122 63L130 57L132 81L120 82Z"/>
  <path stroke="white" stroke-width="3" d="M122 74h8"/>
  <path fill="#eef6f9" d="M374 80L393 81L398 90L383 89Z"/>
  <path stroke-width="4" stroke="#435665" d="M390 99h10M212 114H325"/>
  <path d="M221 113H316" stroke="#bdcbd2"/>
  <path d="M395 111L410 108L411 81Q411 77 407 77H396L394 94H403" stroke="#586b78" stroke-width="4"/>
  <path d="M408 106L410 81Q410 78 407 78H397" stroke="#cfdee3"/>
 </g>
 <use href="#wheel" x="185" y="114"/><use href="#wheel" x="353" y="114"/>
</svg>
<style>
 .profile{display:block;width:100%;color:var(--control-line)}
</style>
