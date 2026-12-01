<svelte:options namespace="svg" />

<script lang="ts">
  // a person in the town drawing, feet at x, y, about 60 units tall
  import type { Badge, Pose } from './geometry'

  let {
    kind,
    x,
    y,
    facing = 1,
    pose = 'idle',
    carrying = false,
    badge = '',
    progress = -1,
    fade = 1,
  }: {
    kind: string
    x: number
    y: number
    facing?: 1 | -1
    pose?: Pose
    carrying?: boolean
    badge?: Badge
    progress?: number
    fade?: number
  } = $props()

  interface Look {
    coat: string
    sleeve: string
    legs: string
    hat: string
  }
  const looks: Record<string, Look> = {
    you: { coat: '#d6127e', sleeve: '#a80d62', legs: '#3b2a34', hat: 'brim' },
    rival: { coat: '#23808a', sleeve: '#17626b', legs: '#27363c', hat: 'cap' },
    porter: { coat: '#3c6fa3', sleeve: '#2c5682', legs: '#3a3a3a', hat: 'flat' },
    clerk: { coat: '#2c3e66', sleeve: '#1f2d4d', legs: '#23283a', hat: 'peak' },
    lamplighter: { coat: '#8a5a3a', sleeve: '#6b4429', legs: '#3b302a', hat: 'bowler' },
  }
  const look = $derived(looks[kind] ?? { coat: '#6d7a80', sleeve: '#56626a', legs: '#33393d', hat: 'flat' })
  const ring = 2 * Math.PI * 16
</script>

<g class="fig {pose}" transform="translate({x} {y})" opacity={fade}>
  <ellipse class="shadow" rx="14" ry="4.5" />
  <g transform="scale({facing} 1)">
    <g class="body">
      <g class="leg back">
        <rect x="-6.5" y="-21" width="6" height="21" rx="3" fill={look.legs} />
        <rect x="-7.5" y="-5" width="8.5" height="5" rx="2" class="ink" />
      </g>
      <g class="leg front">
        <rect x="0.5" y="-21" width="6" height="21" rx="3" fill={look.legs} />
        <rect x="-0.5" y="-5" width="8.5" height="5" rx="2" class="ink" />
      </g>
      <g class="upper">
        <path d="M-10 -43 Q-11.5 -30 -13 -17 H13 Q11.5 -30 10 -43 Q0 -47 -10 -43 Z" fill={look.coat} class="line" />
        {#if kind === 'porter'}
          <path d="M-6.5 -36 H7.5 L9.5 -18 H-8.5 Z" fill="#f3efe4" class="thin" />
        {:else if kind === 'clerk'}
          <path d="M0 -43 V-18" class="buttons" />
        {:else if kind === 'you'}
          <rect x="-8" y="-46" width="16" height="5" rx="2.5" fill="#ffd75e" class="thin" />
        {/if}
        {#if carrying}
          <g class="bundle">
            <rect x="5" y="-36" width="15" height="12" rx="3" fill="#a57a49" class="thin" />
            <path d="M12.5 -36 V-24 M5 -30 H20" stroke="#5a3f22" stroke-width="1.4" />
          </g>
        {/if}
        {#if kind === 'lamplighter'}
          <path d="M3 -24 L13 -80" stroke="#5a4632" stroke-width="3" stroke-linecap="round" />
          <circle cx="13.5" cy="-82" r="3.2" fill="#ffcf5a" class="thin" />
        {/if}
        <g class="arm">
          <rect x="-3" y="-41" width="6" height="19" rx="3" fill={look.sleeve} class="thin" />
          <circle cx="0" cy="-22" r="3" fill="#f1c7a1" class="thin" />
        </g>
        <g class="head">
          <circle cx="1" cy="-52" r="9" fill="#f1c7a1" class="line" />
          <circle cx="5.5" cy="-54" r="1.4" class="ink" />
          <circle cx="10" cy="-51" r="2" fill="#f1c7a1" />
          {#if look.hat === 'brim'}
            <rect x="-13" y="-61" width="28" height="4.5" rx="2.25" class="ink" />
            <rect x="-7.5" y="-71" width="17" height="11" rx="3.5" class="ink" />
            <rect x="-7.5" y="-63" width="17" height="2.5" fill="#d6127e" />
          {:else if look.hat === 'cap'}
            <path d="M-9 -57 Q1 -67 10.5 -57.5 L16 -56 Q12 -54 -9 -55 Z" fill="#3b4a50" class="thin" />
          {:else if look.hat === 'flat'}
            <path d="M-9.5 -56.5 Q1 -66 10.5 -57 L15 -55.5 Q11 -54 -9.5 -54.5 Z" fill="#6b4a2b" class="thin" />
          {:else if look.hat === 'peak'}
            <rect x="-9" y="-66" width="19" height="9" rx="2" fill="#2c3e66" class="thin" />
            <rect x="-9" y="-60" width="19" height="2.5" fill="#e0b84a" />
            <path d="M9 -57.5 L17 -56 L9 -55 Z" class="ink" />
          {:else if look.hat === 'bowler'}
            <path d="M-8 -58 Q1 -72 10 -58 Z" fill="#2e2a28" />
            <rect x="-11" y="-59.5" width="23" height="3.5" rx="1.75" fill="#2e2a28" />
          {/if}
        </g>
      </g>
    </g>
  </g>
  {#if badge}
    <g transform="translate(0 -88)">
      {#if progress >= 0}
        <circle r="16" class="track" />
        <circle
          r="16"
          class="done"
          stroke-dasharray="{Math.min(progress, 1) * ring} {ring}"
          transform="rotate(-90)"
        />
      {/if}
      <circle r="12.5" class="chip" />
      {#if badge === 'search'}
        <circle cx="-2" cy="-2" r="5" class="icon" />
        <path d="M1.8 1.8 L6.5 6.5" class="icon heavy" />
      {:else if badge === 'watch'}
        <path d="M-8.5 0 Q0 -8 8.5 0 Q0 8 -8.5 0 Z" class="icon" />
        <circle r="2.8" class="ink" />
      {:else if badge === 'talk'}
        <path d="M-7.5 -5.5 H7.5 V3.5 H-1 L-5 7 V3.5 H-7.5 Z" class="icon" />
      {:else if badge === 'take'}
        <rect x="-6" y="-5" width="12" height="10" rx="2" fill="#a57a49" class="thin" />
        <path d="M0 -5 V5 M-6 0 H6" stroke="#5a3f22" stroke-width="1.3" />
      {/if}
    </g>
  {/if}
</g>

<style>
  .fig {
    transition: opacity 0.4s;
  }
  .shadow {
    fill: rgba(40, 28, 18, 0.22);
  }
  .ink {
    fill: #2b2420;
  }
  .line {
    stroke: #2b2420;
    stroke-width: 1.8;
  }
  .thin {
    stroke: #2b2420;
    stroke-width: 1.3;
  }
  .buttons {
    stroke: #e0b84a;
    stroke-width: 2;
    stroke-dasharray: 2 4;
  }
  .leg,
  .arm,
  .head,
  .upper {
    transform-box: fill-box;
  }
  .leg,
  .arm {
    transform-origin: 50% 0;
  }
  .head,
  .upper {
    transform-origin: 50% 100%;
  }
  .walk .leg.front {
    animation: stride 0.52s ease-in-out infinite alternate;
  }
  .walk .leg.back {
    animation: stride 0.52s ease-in-out infinite alternate-reverse;
  }
  .walk .arm {
    animation: stride 0.52s ease-in-out infinite alternate-reverse;
  }
  .walk .body {
    animation: bob 0.26s ease-in-out infinite alternate;
  }
  .talk .head {
    animation: nod 0.8s ease-in-out infinite alternate;
  }
  .talk .arm {
    animation: gesture 1.6s ease-in-out infinite;
  }
  .search .upper {
    animation: bend 1.8s ease-in-out infinite;
  }
  @keyframes stride {
    from {
      transform: rotate(24deg);
    }
    to {
      transform: rotate(-24deg);
    }
  }
  @keyframes bob {
    to {
      transform: translateY(-2px);
    }
  }
  @keyframes nod {
    from {
      transform: rotate(-3deg);
    }
    to {
      transform: rotate(4deg);
    }
  }
  @keyframes gesture {
    0%,
    100% {
      transform: rotate(0deg);
    }
    50% {
      transform: rotate(-50deg);
    }
  }
  @keyframes bend {
    0%,
    100% {
      transform: rotate(0deg);
    }
    45%,
    60% {
      transform: rotate(16deg);
    }
  }
  .track {
    fill: none;
    stroke: rgba(43, 36, 32, 0.25);
    stroke-width: 3.5;
  }
  .done {
    fill: none;
    stroke: #d6127e;
    stroke-width: 3.5;
    stroke-linecap: round;
  }
  .chip {
    fill: #fffdf6;
    stroke: #2b2420;
    stroke-width: 1.8;
  }
  .icon {
    fill: #fffdf6;
    stroke: #2b2420;
    stroke-width: 1.8;
    stroke-linejoin: round;
  }
  .heavy {
    stroke-width: 2.6;
    stroke-linecap: round;
  }
  @media (prefers-reduced-motion: reduce) {
    .fig * {
      animation: none !important;
    }
  }
</style>
