<script lang="ts">
  import { push } from "svelte-spa-router";

  export let text: string = "";
  export let className: string = "";

  interface ParsedSegment {
    type: "text" | "mention" | "hashtag";
    content: string;
    username?: string; // untuk mention
    tag?: string; // untuk hashtag
  }

  function parseText(text: string): ParsedSegment[] {
    const segments: ParsedSegment[] = [];
    const regex = /(@\w+|#\w+)/g;

    let lastIndex = 0;
    let match;

    while ((match = regex.exec(text)) !== null) {
      // Add text before match
      if (match.index > lastIndex) {
        segments.push({
          type: "text",
          content: text.slice(lastIndex, match.index),
        });
      }

      // Add mention or hashtag
      const matched = match[0];
      if (matched.startsWith("@")) {
        segments.push({
          type: "mention",
          content: matched,
          username: matched.slice(1), // Remove @
        });
      } else if (matched.startsWith("#")) {
        segments.push({
          type: "hashtag",
          content: matched,
          tag: matched.slice(1), // Remove #
        });
      }

      lastIndex = regex.lastIndex;
    }

    // Add remaining text
    if (lastIndex < text.length) {
      segments.push({
        type: "text",
        content: text.slice(lastIndex),
      });
    }

    return segments;
  }

  function handleMentionClick(username: string) {
    push(`/profile/${username}`);
  }

  function handleHashtagClick(tag: string) {
    push(`/explore?search=${encodeURIComponent("#" + tag)}`);
  }

  $: parsedSegments = parseText(text);
</script>

<span class="rich-text {className}">
  {#each parsedSegments as segment}
    {#if segment.type === "text"}
      {segment.content}
    {:else if segment.type === "mention"}
      <button
        class="mention"
        on:click={() => handleMentionClick(segment.username)}
      >
        {segment.content}
      </button>
    {:else if segment.type === "hashtag"}
      <button class="hashtag" on:click={() => handleHashtagClick(segment.tag)}>
        {segment.content}
      </button>
    {/if}
  {/each}
</span>

<style>
  .rich-text {
    display: inline;
    word-wrap: break-word;
  }

  .mention,
  .hashtag {
    background: none;
    border: none;
    padding: 0;
    margin: 0;
    font: inherit;
    cursor: pointer;
    text-decoration: none;
    display: inline;
  }

  .mention {
    color: #1da1f2; /* Twitter blue */
    font-weight: 600;
  }

  .mention:hover {
    text-decoration: underline;
  }

  .hashtag {
    color: #1da1f2; /* Same color or different */
    font-weight: 600;
  }

  .hashtag:hover {
    text-decoration: underline;
  }
</style>
