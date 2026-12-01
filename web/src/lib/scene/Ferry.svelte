<svelte:options namespace="svg" />

<script lang="ts">
  // the ferry, moored at x, y just south of the dock's quay; shift moves her out to sea
  // when she sails
  let { x, y, ringing, shift }: { x: number; y: number; ringing: boolean; shift: number } = $props()
</script>

{#if shift === 0}
  <g transform="translate({x} {y})">
    <rect x="-36" y="-16" width="30" height="84" fill="#b8946a" class="o1" />
    <path d="M-36 0 H-6 M-36 16 H-6 M-36 32 H-6 M-36 48 H-6" stroke="#8a6a46" stroke-width="2" />
  </g>
{/if}
<g transform="translate({x + shift} {y})">
  <g class="float">
    <path d="M-160 76 H172 L152 128 H-140 Z" fill="#1f3b4d" class="o" />
    <path d="M-156 104 H167 L163 112 H-149 Z" fill="#b8432f" />
    <rect x="-158" y="66" width="328" height="14" rx="3" fill="#ece6d8" class="o" />
    <rect x="-70" y="24" width="156" height="44" rx="6" fill="#f6f3ec" class="o" />
    {#each [-52, -32, -12, 8, 28, 48, 68] as cx (cx)}
      <circle {cx} cy="46" r="6.5" fill="#8cc3d8" class="o1" />
    {/each}
    <rect x="-76" y="17" width="168" height="10" rx="3" fill="#c9473a" class="o" />
    <rect x="102" y="-16" width="30" height="84" fill="#e8b84a" class="o" />
    <rect x="102" y="-16" width="30" height="14" fill="#262626" class="o" />
    <g class="smoke">
      <circle cx="117" cy="-24" r="9" /><circle cx="117" cy="-24" r="9" /><circle cx="117" cy="-24" r="9" />
    </g>
    <path d="M-146 66 V20 H-128" fill="none" stroke="#4a4a4a" stroke-width="3.5" />
    <g transform="translate(-128 22)" class:ringing>
      <g class="rings">
        <circle cy="14" r="16" /><circle cy="14" r="16" /><circle cy="14" r="16" />
      </g>
      <g class="bell">
        <path d="M-11 24 Q-11 2 0 0 Q11 2 11 24 Z" fill="#e0aa22" class="o1" />
        <circle cy="26" r="3.5" fill="#7a5a10" />
      </g>
    </g>
  </g>
</g>

<style>
  .o {
    stroke: #2b2420;
    stroke-width: 2;
    stroke-linejoin: round;
  }
  .o1 {
    stroke: #2b2420;
    stroke-width: 1.4;
  }
  .float {
    animation: float 3.4s ease-in-out infinite alternate;
  }
  @keyframes float {
    to {
      transform: translateY(4px);
    }
  }
  .smoke circle {
    fill: #eef1f2;
    opacity: 0;
    transform-box: fill-box;
    transform-origin: center;
    animation: puff 3.6s linear infinite;
  }
  .smoke circle:nth-child(2) {
    animation-delay: 1.2s;
  }
  .smoke circle:nth-child(3) {
    animation-delay: 2.4s;
  }
  @keyframes puff {
    0% {
      transform: translate(0, 0) scale(0.6);
      opacity: 0.9;
    }
    100% {
      transform: translate(-34px, -60px) scale(2.1);
      opacity: 0;
    }
  }
  .bell {
    transform-box: fill-box;
    transform-origin: 50% 0;
  }
  .ringing .bell {
    animation: ring 0.32s ease-in-out infinite alternate;
  }
  @keyframes ring {
    from {
      transform: rotate(-28deg);
    }
    to {
      transform: rotate(28deg);
    }
  }
  .rings circle {
    fill: none;
    stroke: #ffd75e;
    stroke-width: 4;
    opacity: 0;
    transform-box: fill-box;
    transform-origin: center;
  }
  .ringing .rings circle {
    animation: ripple 1.05s ease-out infinite;
  }
  .ringing .rings circle:nth-child(2) {
    animation-delay: 0.35s;
  }
  .ringing .rings circle:nth-child(3) {
    animation-delay: 0.7s;
  }
  @keyframes ripple {
    0% {
      transform: scale(0.4);
      opacity: 0.95;
    }
    100% {
      transform: scale(2.8);
      opacity: 0;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    g {
      animation: none !important;
    }
  }
</style>
