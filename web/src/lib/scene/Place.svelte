<svelte:options namespace="svg" />

<script lang="ts">
  // one room of the town, drawn around its centre x, y: the ground people
  // stand on, and the building behind it. A door is about as tall as a
  // person (60 units); buildings are about twice that.
  let { id, x, y }: { id: string; x: number; y: number } = $props()
</script>

<g class="place" transform="translate({x} {y})">
  {#if id === 'market'}
    <rect x="-100" y="-58" width="200" height="122" rx="18" fill="url(#cobble)" class="o" />
    {#each [{ dx: -62, awning: 'url(#awnRed)' }, { dx: 62, awning: 'url(#awnBlue)' }] as s (s.dx)}
      <g transform="translate({s.dx} -36)">
        <rect x="-24" y="-2" width="52" height="16" class="shade" />
        <path d="M-25 -10 V12 M25 -10 V12" stroke="#6b4a2b" stroke-width="3" />
        <rect x="-27" y="-6" width="54" height="16" rx="2" fill="#9a6a40" class="o1" />
        <ellipse cx="-14" cy="-5" rx="7" ry="3" fill="#bcc9cf" class="o1" />
        <ellipse cx="0" cy="-5" rx="7" ry="3" fill="#bcc9cf" class="o1" />
        <ellipse cx="14" cy="-5" rx="7" ry="3" fill="#bcc9cf" class="o1" />
        <path d="M-32 -28 H32 L28 -12 H-28 Z" fill={s.awning} class="o1" />
      </g>
    {/each}
    <g transform="translate(84 -2)">
      <ellipse cx="3" cy="4" rx="11" ry="11" class="shade" />
      <circle r="10" fill="#9a6a40" class="o1" />
      <circle r="6" fill="none" stroke="#6b4a2b" stroke-width="1.5" />
    </g>
    <g transform="translate(-86 0)">
      <rect x="-9" y="-8" width="22" height="18" class="shade" />
      <rect x="-12" y="-11" width="22" height="18" fill="#c8a06a" class="o1" />
      <ellipse cx="-4" cy="-4" rx="5" ry="2.2" fill="#bcc9cf" />
      <ellipse cx="3" cy="0" rx="5" ry="2.2" fill="#bcc9cf" />
    </g>
  {:else if id === 'inn'}
    <rect x="-66" y="-24" width="132" height="58" rx="14" fill="#dacca9" class="o" />
    <rect x="-50" y="-104" width="124" height="88" class="shade" />
    <rect x="28" y="-158" width="14" height="32" fill="#8e7d6c" class="o" />
    <g class="smoke">
      <circle cx="35" cy="-164" r="6" /><circle cx="35" cy="-164" r="6" /><circle cx="35" cy="-164" r="6" />
    </g>
    <rect x="-58" y="-112" width="116" height="90" fill="#efe0bf" class="o" />
    <path d="M-58 -68 H58" stroke="#8a5c3d" stroke-width="4" />
    <path d="M-72 -106 L0 -158 L72 -106 Z" fill="#b5533c" />
    <path d="M0 -158 L72 -106 H0 Z" fill="#9d4534" />
    <path d="M-72 -106 L0 -158 L72 -106 Z" fill="none" class="o" />
    <rect x="-48" y="-100" width="22" height="20" fill="#ffd56b" class="o1" />
    <rect x="-16" y="-100" width="22" height="20" fill="#ffd56b" class="o1" />
    <rect x="-48" y="-56" width="22" height="20" fill="#ffd56b" class="o1" />
    <path d="M-37 -100 V-80 M-5 -100 V-80 M-37 -56 V-36" stroke="#8a5c3d" stroke-width="1.5" />
    <path d="M12 -22 V-66 Q25 -80 38 -66 V-22 Z" fill="#6b3f26" class="o" />
    <circle cx="33" cy="-42" r="1.8" fill="#e0b84a" />
    <path d="M58 -96 H76 V-90" fill="none" stroke="#3b2f25" stroke-width="2.5" />
    <circle cx="76" cy="-80" r="17" fill="#ffd56b" opacity="0.35" class="flick" />
    <rect x="70" y="-90" width="12" height="15" rx="3" fill="#ffd56b" class="o1" />
  {:else if id === 'ropewalk'}
    <rect x="-104" y="-22" width="208" height="54" rx="14" fill="#d8c9a4" class="o" />
    <rect x="-90" y="-90" width="196" height="72" class="shade" />
    <rect x="-98" y="-96" width="196" height="74" fill="#6e5139" class="o" />
    <path d="M-92 -72 H92 M-92 -60 H92 M-92 -48 H92" stroke="#e8d3a0" stroke-width="3" />
    {#each [-98, -49, 0, 49, 98] as px (px)}
      <rect x={px - 3.5} y="-100" width="7" height="78" fill="#8a5c3d" class="o1" />
    {/each}
    <path d="M-110 -92 L-98 -118 H98 L110 -92 Z" fill="#7a4a32" class="o" />
    <path d="M-104 -96 H104" stroke="#9a6447" stroke-width="3" />
    <g transform="translate(84 4)">
      <circle r="10" fill="none" stroke="#c9a66b" stroke-width="5" />
      <circle r="10" fill="none" stroke="#3b2f25" stroke-width="1" />
    </g>
  {:else if id === 'bridge'}
    <rect x="-62" y="-18" width="124" height="50" rx="14" fill="url(#cobble)" class="o" />
    <rect x="-18" y="-116" width="52" height="104" class="shade" />
    <rect x="-26" y="-124" width="52" height="112" fill="#d4c9b2" class="o" />
    <rect x="-18" y="-98" width="36" height="52" rx="8" fill="#e2d9c5" />
    <rect x="-34" y="-126" width="10" height="114" rx="4" fill="#b3a690" class="o" />
    <rect x="24" y="-126" width="10" height="114" rx="4" fill="#b3a690" class="o" />
    {#each [-48, 48] as lx (lx)}
      <path d="M{lx} -12 V-46" stroke="#3b2f25" stroke-width="3" />
      <circle cx={lx} cy="-50" r="13" fill="#ffd56b" opacity="0.3" class="flick" />
      <circle cx={lx} cy="-50" r="5.5" fill="#ffd56b" class="o1" />
    {/each}
  {:else if id === 'warehouse'}
    <rect x="-100" y="-22" width="200" height="54" rx="14" fill="#d8c9a4" class="o" />
    <rect x="-84" y="-126" width="184" height="108" class="shade" />
    <rect x="-92" y="-132" width="184" height="110" fill="#b0603e" class="o" />
    <rect x="-92" y="-132" width="184" height="110" fill="url(#brick)" />
    <rect x="-100" y="-148" width="200" height="20" rx="3" fill="#5b4a42" class="o" />
    <rect x="-76" y="-116" width="26" height="20" rx="2" fill="#3b2a22" class="o1" />
    <rect x="50" y="-116" width="26" height="20" rx="2" fill="#3b2a22" class="o1" />
    <rect x="-27" y="-84" width="54" height="62" fill="#5a3523" class="o" />
    <path d="M0 -84 V-22 M-27 -53 H27" stroke="#3b2316" stroke-width="2" />
    <circle cx="0" cy="-60" r="6.5" fill="#c0392b" class="o1" />
    {#each [[-78, -2], [76, -2], [76, -22]] as [cx, cy] (`${cx},${cy}`)}
      <g transform="translate({cx} {cy})">
        <rect x="-9" y="-9" width="24" height="20" class="shade" />
        <rect x="-12" y="-12" width="24" height="20" fill="#c8a06a" class="o1" />
        <path d="M-12 -12 L12 8 M12 -12 L-12 8" stroke="#8a6a3e" stroke-width="1.5" />
      </g>
    {/each}
  {:else if id === 'customs'}
    <rect x="-60" y="-20" width="120" height="52" rx="14" fill="url(#cobble)" class="o" />
    <rect x="50" y="-106" width="120" height="88" class="shade" />
    <rect x="42" y="-112" width="120" height="90" fill="#e4ddcd" class="o" />
    <path d="M34 -108 L102 -146 L170 -108 Z" fill="#cbc2ad" class="o" />
    {#each [56, 80, 124, 148] as cx (cx)}
      <rect x={cx - 4} y="-104" width="8" height="78" fill="#f7f3ea" class="o1" />
    {/each}
    <path d="M90 -22 V-70 Q102 -82 114 -70 V-22 Z" fill="#46565f" class="o" />
    <rect x="80" y="-26" width="44" height="7" fill="#cfc6b2" class="o1" />
    <path d="M102 -146 V-182" stroke="#3b2f25" stroke-width="3" />
    <path class="flag o1" d="M103.5 -182 H136 V-163 H103.5 Z" fill="#2f6d8f" />
  {:else if id === 'dock'}
    <rect x="-122" y="-20" width="260" height="56" class="shade" />
    <rect x="-130" y="-26" width="260" height="56" fill="#a98058" class="o" />
    <rect x="-130" y="-26" width="260" height="56" fill="url(#planks)" />
    <rect x="-130" y="24" width="260" height="8" fill="#7d5a3a" class="o1" />
    {#each [[-114, -12], [114, -12], [-72, 18], [72, 18]] as [cx, cy] (`${cx},${cy}`)}
      <circle {cx} {cy} r="5.5" fill="#3a3a3a" class="o1" />
    {/each}
    <g transform="translate(96 2)">
      <circle r="9" fill="none" stroke="#d9c79b" stroke-width="4.5" />
      <circle r="9" fill="none" stroke="#3b2f25" stroke-width="1" />
    </g>
    <g transform="translate(-100 0)">
      <rect x="-9" y="-9" width="24" height="20" class="shade" />
      <rect x="-12" y="-12" width="24" height="20" fill="#c8a06a" class="o1" />
      <path d="M-12 -12 L12 8 M12 -12 L-12 8" stroke="#8a6a3e" stroke-width="1.5" />
    </g>
  {:else}
    <rect x="-66" y="-24" width="132" height="58" rx="14" fill="#dacca9" class="o" />
    <rect x="-42" y="-96" width="92" height="76" class="shade" />
    <rect x="-50" y="-102" width="100" height="80" fill="#efe0bf" class="o" />
    <path d="M-62 -98 L0 -140 L62 -98 Z" fill="#5b6870" class="o" />
    <path d="M-12 -22 V-66 Q0 -78 12 -66 V-22 Z" fill="#6b3f26" class="o" />
  {/if}
</g>

<style>
  .o {
    stroke: #3b2f25;
    stroke-width: 2;
    stroke-linejoin: round;
  }
  .o1 {
    stroke: #3b2f25;
    stroke-width: 1.4;
    stroke-linejoin: round;
  }
  .shade {
    fill: rgba(40, 28, 18, 0.18);
  }
  .flick {
    animation: flick 1.8s steps(5) infinite alternate;
  }
  @keyframes flick {
    0% {
      opacity: 0.4;
    }
    40% {
      opacity: 0.22;
    }
    70% {
      opacity: 0.36;
    }
    100% {
      opacity: 0.28;
    }
  }
  .flag {
    transform-box: fill-box;
    transform-origin: 0 50%;
    animation: wave 1.4s ease-in-out infinite alternate;
  }
  @keyframes wave {
    to {
      transform: skewY(7deg) scaleX(0.9);
    }
  }
  .smoke circle {
    fill: #e9ecee;
    opacity: 0;
    transform-box: fill-box;
    transform-origin: center;
    animation: puff 4s linear infinite;
  }
  .smoke circle:nth-child(2) {
    animation-delay: 1.33s;
  }
  .smoke circle:nth-child(3) {
    animation-delay: 2.66s;
  }
  @keyframes puff {
    0% {
      transform: translate(0, 0) scale(0.6);
      opacity: 0.85;
    }
    100% {
      transform: translate(18px, -46px) scale(2);
      opacity: 0;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .place * {
      animation: none !important;
    }
  }
</style>
