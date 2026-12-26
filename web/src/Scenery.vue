<script setup lang="ts">
defineProps<{ id: number }>()
</script>
<template>
  <svg class="scene" viewBox="0 0 220 116" fill="none" aria-hidden="true">
    <defs>
      <linearGradient :id="'fade' + id" x1="0" x2="1" y1=".8" y2=".6">
        <stop stop-color="currentColor" stop-opacity="0" />
        <stop stop-color="currentColor" offset="1" />
      </linearGradient>
    </defs>
    <g :fill="'url(#fade' + id + ')'">
      <circle cx="160" cy="49" r="46" opacity=".085" />
      <path
        d="M10 56h94q0-9-13-9c-4-17-27-13-29-4q-18-4-22 8H20ZM166 31h60q-5-10-16-8c-9-19-29-8-30 1q-10-1-14 7"
        opacity=".15"
      />
      <g v-if="id === 1">
        <circle cx="143" cy="44" r="16" fill="#ffce72" />
        <path d="M8 100 98 51 118 64 172 23 230 70V110H8Z" opacity=".22" />
        <path d="m151 40 21-17 26 22-21-10-8 6-4-6Z" fill="white" opacity=".86" />
        <path d="m20 105 111-48 19 10 47-24 29 9v58H20Z" opacity=".34" />
        <path d="M6 110Q70 97 125 84T220 60v51Z" opacity=".5" />
        <path d="M35 112q74-14 124-19t66-14v33Z" opacity=".7" />
        <g fill="currentColor" opacity=".72">
          <path d="m190 49-8 15h4l-8 11h5l-9 14h32l-9-14h5l-8-11h4Z" />
          <path d="m171 66-6 13h3l-8 12h22l-8-12h3Zm38-5-7 14h3l-7 10h22l-8-10h4Z" />
        </g>
      </g>
      <g v-else-if="id === 2">
        <circle cx="115" cy="53" r="13" fill="#ffcc74" />
        <path d="M20 80q90-22 124-13t80-10v54H20Z" opacity=".22" />
        <path d="M50 74q48-4 89 10t89-9v37H50Z" opacity=".37" />
        <path d="M24 110q70-16 121-16t80-8v26H24Z" opacity=".55" />
        <path d="M159 21v48h-35Z" fill="currentColor" opacity=".66" />
        <path d="M164 31q22 18 29 38h-29Z" fill="currentColor" opacity=".34" />
        <path d="M119 73h79l-14 10h-52Z" fill="currentColor" opacity=".85" />
        <path
          d="M109 88h60m-18 5h33m-82 0h24"
          stroke="white"
          stroke-width="2"
          stroke-linecap="round"
          opacity=".9"
        />
      </g>
      <g v-else>
        <path d="M0 108Q86 40 144 73T229 69V111H0Z" opacity=".19" />
        <path d="M34 109Q104 109 158 77T230 61V111H34Z" opacity=".33" />
        <path d="M20 109Q70 68 147 94T225 91V112H20Z" opacity=".48" />
        <g fill="currentColor">
          <path d="M150 62C140 51 131 42 131 30a24 24 0 0 1 48 0c0 12-9 21-19 32Z" opacity=".65" />
          <path d="M152 62C141 39 137 19 155 6c17 13 14 33 3 56Z" fill="white" opacity=".66" />
          <path d="M149 65h12l-2 7h-8Z" opacity=".85" />
          <path d="M100 67q-9-10-9-16a11 11 0 1 1 22 0q0 6-9 16Zm0 2h4v3h-4Z" opacity=".4" />
        </g>
      </g>
    </g>
    <path
      d="M81 28q6 0 9 5 2-6 8-7m7-9q4 0 6 3 1-4 6-5"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      opacity=".48"
    />
  </svg>
</template>
