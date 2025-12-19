<script lang="ts">
  import { userSession } from "../store/userSession";
  import { get } from "svelte/store";
  import { onMount } from "svelte";
  import NewMessageModal from "./NewMessageModal.svelte";
  import { uploadFile } from "../libs/upload";
  import ManageParticipantsModal from "./ManageParticipantsModal.svelte";
  import MessageSearchModal from "./MessageSearchModal.svelte";
  import RichText from "./RichText.svelte";

  type Message = {
    id: string;
    chat_id: string;
    sender_id: number;
    content: string;
    type: string;
    media: { url: string; type: string }[];
    sent_at: string;
  };

  type Conversation = {
    id: string;
    name: string;
    avatar: string;
    last: string;
    when: string;
    participants: number[];
    messages?: Message[];
  };

  let conversations: Conversation[] = [];
  let activeConv: Conversation | null = null;

  let showNewMsgModal = false;
  let messageInput = "";
  let socket: WebSocket;
  let aiErrorMsg = "";
  let showAddPeopleModal = false;
  let showRemovePeopleModal = false;
  let showSearchModal = false;

  async function unsendMessage(messageId: string) {
    const userId = get(userSession).id;
    try {
      const res = await fetch(
        `http://localhost:8080/api/messages/${messageId}`,
        {
          method: "DELETE",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ sender_id: String(userId) }),
        }
      );
      const data = await res.json();
      if (data.success) {
        // Option A: hilangkan pesan
        activeConv.messages = activeConv.messages.filter(
          (m) => m.id !== messageId
        );

        // Option B: ganti isinya dengan placeholder
        // activeConv.messages = activeConv.messages.map(m =>
        //   m.id === messageId
        //     ? { ...m, content: "This message was unsent.", type: "info" }
        //     : m
        // );
      } else {
        console.warn("Unsend failed:", data.message);
      }
    } catch (err) {
      console.error("Error unsendMessage:", err);
    }
  }

  // helper utk nge‐throw kalau HTTP error
  const api = async (path: string, init?: RequestInit) => {
    const res = await fetch(`http://localhost:8080${path}`, init);
    if (!res.ok) throw new Error(`HTTP ${res.status} ${res.statusText}`);
    return res;
  };

  function connectSocket() {
    socket = new WebSocket("ws://localhost:8080/ws");
    socket.onopen = () => console.log("✅ WebSocket connected");
    socket.onmessage = (ev) => {
      const inc = JSON.parse(ev.data);
      if (activeConv?.id !== inc.chat_id) return;
      // normalize jadi { id, sender_id, content, sent_at, ... }
      const msg = {
        id: inc.message_id,
        chat_id: inc.chat_id,
        sender_id: inc.sender_id,
        content: inc.content,
        type: inc.type,
        media: inc.media,
        sent_at: inc.sent_at,
      };
      // hindari duplikat
      activeConv.messages = activeConv.messages || [];
      if (activeConv.messages.some((m) => m.id === msg.id)) return;
      activeConv.messages = [...activeConv.messages, msg];
    };
    socket.onclose = () => setTimeout(connectSocket, 3000);
  }

  // connect WS sekali on mount
  onMount(() => {
    connectSocket();
  });

  userSession.subscribe(({ id }) => {
    if (id) {
      console.log("👤 Detected user id:", id);
      loadConversations(id);
    }
  });

  $: userId = get(userSession).id;

  async function deleteConversation(chatId: string) {
    const userId = get(userSession).id;
    if (!userId) {
      console.error("⚠️ User not logged in");
      return;
    }

    if (!confirm("Are you sure you want to delete this conversation?")) {
      return;
    }

    try {
      const res = await fetch("http://localhost:8080/api/conversations", {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ chat_id: chatId, user_id: userId }),
      });
      const data = await res.json();

      if (data.success) {
        // Hapus percakapan dari daftar
        conversations = conversations.filter((c) => c.id !== chatId);
        if (activeConv?.id === chatId) {
          activeConv = null; // Reset active conversation jika sedang dibuka
        }
        console.log("✅ Conversation deleted:", chatId);
      } else {
        console.warn("❌ Failed to delete conversation:", data.message);
      }
    } catch (err) {
      console.error("❌ Error deleting conversation:", err);
    }
  }

  async function loadConversations(userId: number) {
    try {
      console.log("🔄 loading conversations… for user", userId);
      const res = await api(`/api/conversations?user_id=${userId}`);
      conversations = await res.json();
      console.log("✅ got conversations:", conversations);
    } catch (err) {
      console.error("❌ loadConversations failed:", err);
    }
  }

  async function addPeopleToChat(users: { id: number }[]) {
    if (!activeConv) {
      console.error("⚠️ No active conversation selected");
      return;
    }

    const payload = {
      chat_id: activeConv.id,
      user_ids: users.map((user) => user.id), // Ambil hanya ID dari setiap pengguna
    };

    console.log("📤 Sending payload to add people:", payload);

    try {
      const res = await fetch(
        "http://localhost:8080/api/conversations/add-people",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        }
      );

      // Log respons sebelum parsing
      const text = await res.text();
      console.log("📥 Raw response from server:", text);

      // Coba parsing JSON
      const data = JSON.parse(text);

      if (data.success) {
        console.log("✅ People added to chat:", payload.user_ids);
        alert("People successfully added to the chat!");

        // Reload conversations to get updated chat name
        const userId = get(userSession).id;
        if (userId) {
          await loadConversations(userId);
          const updatedConv = conversations.find((c) => c.id === activeConv.id);
          if (updatedConv) {
            activeConv.name = updatedConv.name; // Perbarui nama percakapan di UI
          }
        }
      } else {
        console.warn("❌ Failed to add people:", data.message);
      }
    } catch (err) {
      console.error("❌ Error adding people to chat:", err);
    }
  }

  async function removePeopleFromChat(userIds: number[]) {
    if (!activeConv) {
      console.error("⚠️ No active conversation selected");
      return;
    }

    try {
      const res = await fetch(
        "http://localhost:8080/api/conversations/remove-people",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ chat_id: activeConv.id, user_ids: userIds }),
        }
      );
      const data = await res.json();

      if (data.success) {
        console.log("✅ People removed from chat:", userIds);
        alert("People successfully removed from the chat!");
      } else {
        console.warn("❌ Failed to remove people:", data.message);
      }
    } catch (err) {
      console.error("❌ Error removing people from chat:", err);
    }
  }

  async function selectConv(c: Conversation) {
    console.log("👉 selectConv:", c);
    activeConv = { ...c, messages: [] };
    try {
      const res = await api(`/api/messages?chat_id=${c.id}&page=1&limit=50`);
      const data = await res.json();
      const msgs = Array.isArray(data) ? data : (data.messages ?? []);
      activeConv.messages = msgs
        .map((m) => ({
          ...m,
          media:
            m.media?.map((media) => ({
              ...media,
              type: media.type === "video/*" ? "video/mp4" : media.type, // Perbaiki tipe MIME
            })) || [],
        }))
        .reverse();
      console.log("✅ messages loaded:", activeConv.messages);
    } catch (err) {
      console.error("❌ selectConv failed:", err);
    }
  }

  let selectedFiles: FileList | null = null;

  async function sendMessage() {
    const userId = get(userSession).id;
    if (
      ((!messageInput || messageInput.trim() === "") &&
        (!selectedFiles || selectedFiles.length === 0)) ||
      !activeConv ||
      !userId
    ) {
      return;
    }

    // Reset error message
    aiErrorMsg = "";

    // 1. Cek isi pesan ke AI (hanya untuk teks)
    if (messageInput && messageInput.trim() !== "") {
      try {
        const aiRes = await fetch("http://localhost:8080/ai/sentiment", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ message: messageInput }),
        });
        const aiData = await aiRes.json();

        if (aiData.result === "harmful") {
          aiErrorMsg =
            "❌ Pesan tidak boleh dikirim karena mengandung konten negatif.";
          return; // Stop disini, jangan lanjut ke upload media
        }
      } catch (err) {
        console.error("AI check error:", err);
        aiErrorMsg = "❌ Gagal memproses pesan. Coba lagi.";
        return; // Stop disini juga
      }
    }

    // 2. Unggah media ke Supabase
    let mediaUrls: { url: string; type: string }[] = [];
    if (selectedFiles && selectedFiles.length > 0) {
      for (let i = 0; i < selectedFiles.length; i++) {
        const file = selectedFiles[i];
        try {
          const url = await uploadFile(file, `chat-media/${activeConv.id}`);
          if (url) {
            mediaUrls.push({ url, type: file.type });
          } else {
            aiErrorMsg = "❌ Gagal mengunggah salah satu media.";
            return;
          }
        } catch (err) {
          console.error("Upload error:", err);
          aiErrorMsg = "❌ Gagal mengunggah media. Coba lagi.";
          return;
        }
      }
    }

    // 3. Kirim ke backend
    const body = {
      sender_id: userId,
      chat_id: activeConv.id,
      content: messageInput || "",
      type: selectedFiles && selectedFiles.length > 0 ? "media" : "text",
      media: mediaUrls,
    };

    try {
      await api("/api/messages", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });

      // Clear inputs only on success
      messageInput = "";
      selectedFiles = null;
      const mediaInput = document.getElementById(
        "mediaInput"
      ) as HTMLInputElement;
      if (mediaInput) {
        mediaInput.value = "";
      }

      // Clear any error messages on success
      aiErrorMsg = "";
    } catch (err) {
      console.error("❌ sendMessage failed:", err);
      aiErrorMsg = "❌ Gagal mengirim pesan. Coba lagi.";
    }
  }

  async function handleCreate(e) {
    const members = e.detail; // [ { id: "2", name: "B" } ]
    const userId = get(userSession).id; // misal 1

    if (!userId) {
      console.error("⚠️ cannot create chat – user not logged in");
      return;
    }

    const participants = [
      ...members.map((u) => parseInt(u.id, 10)),
      userId,
    ].sort((a, b) => a - b);

    const existing = (conversations || []).find((c) => {
      if (!c.participants || c.participants.length !== participants.length)
        return false;
      const p = [...c.participants].sort((a, b) => a - b);
      return p.every((id, idx) => id === participants[idx]);
    });

    if (existing) {
      await selectConv(existing);
      showNewMsgModal = false;
      return;
    }

    // 3. Kalau belum ada → bikin yang baru
    const convName =
      members.length > 1
        ? members.map((u) => u.name).join(", ")
        : members[0].name;

    try {
      const res = await api("/api/conversations", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          user_ids: participants,
          name: convName,
        }),
      });
      const { chat_id } = await res.json();

      // 4. Reload & select the brand-new one
      await loadConversations(userId);
      const newConv = conversations.find((c) => c.id === chat_id);
      if (newConv) await selectConv(newConv);

      showNewMsgModal = false;
    } catch (err) {
      console.error("❌ create chat failed:", err);
    }
  }

  function handleMessageSelected(event) {
    const message = event.detail;
    console.log("Selected message:", message);

    // Scroll to message jika sudah ada di chat
    // Atau highlight message untuk sementara
    if (activeConv && activeConv.messages) {
      const messageIndex = activeConv.messages.findIndex(
        (m) => m.id === message.id
      );
      if (messageIndex !== -1) {
        // Message found, scroll to it
        setTimeout(() => {
          const messageElements = document.querySelectorAll(".msg");
          if (messageElements[messageIndex]) {
            messageElements[messageIndex].scrollIntoView({
              behavior: "smooth",
              block: "center",
            });
            // Add highlight effect
            messageElements[messageIndex].classList.add("highlighted");
            setTimeout(() => {
              messageElements[messageIndex].classList.remove("highlighted");
            }, 3000);
          }
        }, 100);
      }
    }
  }
</script>

<div class="messages-page">
  <div class="msg-list">
    <div class="header">
      <h2>Messages</h2>
      <button
        class="header-btn"
        on:click={() => (showNewMsgModal = true)}
        aria-label="New message"
      >
        ✉️
      </button>
    </div>
    <ul class="conversations-list">
      {#each conversations as c}
        <li
          class="conversation-item"
          class:selected={activeConv?.id === c.id}
          on:click={() => selectConv(c)}
          on:keydown={(e) => e.key === "Enter" && selectConv(c)}
          tabindex="0"
          role="button"
        >
          <img src={c.avatar} alt={c.name} class="conversation-avatar" />
          <div class="conversation-info">
            <strong class="conversation-name">{c.name}</strong>
            <p class="conversation-preview">{c.last} · {c.when}</p>
          </div>
          <button
            class="delete-btn"
            on:click={(e) => {
              e.stopPropagation(); // Hindari select conversation saat klik delete
              deleteConversation(c.id);
            }}
            aria-label="Delete conversation"
          >
            🗑️
          </button>
        </li>
      {/each}
    </ul>
    <button class="new-message-btn" on:click={() => (showNewMsgModal = true)}>
      📝 New message
    </button>
  </div>

  <div class="chat-window">
    {#if activeConv}
      <div class="chat-header">
        <div class="chat-header-title">
          <h2>{activeConv.name}</h2>
        </div>
        <div class="chat-header-actions">
          <button
            class="header-action-btn search-btn"
            on:click={() => (showSearchModal = true)}
            aria-label="Search messages"
          >
            <span class="btn-icon">🔍</span>
            <span class="btn-text">Search</span>
          </button>
          <button
            class="header-action-btn add-btn"
            on:click={() => (showAddPeopleModal = true)}
            aria-label="Add people"
          >
            <span class="btn-icon">➕</span>
            <span class="btn-text">Add People</span>
          </button>
          <button
            class="header-action-btn remove-btn"
            on:click={() => (showRemovePeopleModal = true)}
            aria-label="Remove people"
          >
            <span class="btn-icon">➖</span>
            <span class="btn-text">Remove People</span>
          </button>
        </div>
      </div>

      <div class="messages-container">
        {#each activeConv.messages as m (m.id)}
          <div class="msg {m.sender_id === userId ? 'mine' : 'theirs'}">
            {#if m.content}
              <div class="message-content">
                <RichText text={m.content} className="chat-message" />
              </div>
            {/if}

            {#if m.media && m.media.length > 0}
              <div class="media-container">
                {#each m.media as media}
                  {#if media.type.startsWith("image") || media.type === "image/gif"}
                    <img src={media.url} alt="Media" class="media-image" />
                  {:else if media.type.startsWith("video")}
                    <video controls class="media-video">
                      <source src={media.url} type={media.type} />
                      Your browser does not support the video tag.
                    </video>
                  {/if}
                {/each}
              </div>
            {/if}

            <span class="timestamp">
              {new Date(m.sent_at).toLocaleTimeString()}
            </span>

            {#if m.sender_id === userId}
              <button
                class="unsend-btn"
                on:click={() => unsendMessage(m.id)}
                aria-label="Unsend message"
              >
                ×
              </button>
            {/if}
          </div>
        {/each}
      </div>

      <div class="send-box">
        <input
          bind:value={messageInput}
          placeholder="Type a message..."
          on:keydown={(e) => e.key === "Enter" && sendMessage()}
          class="message-input"
        />
        <label class="file-input-label" aria-label="Add media">
          <span class="file-icon">📎</span>
          <input
            type="file"
            id="mediaInput"
            accept="image/*,video/*,image/gif"
            multiple
            on:change={(e) => (selectedFiles = e.target.files)}
            class="file-input"
          />
        </label>
        <button
          class="send-btn"
          on:click={sendMessage}
          aria-label="Send message"
        >
          ➤
        </button>
      </div>

      <!-- Error message should be here, right after send-box -->
      {#if aiErrorMsg}
        <div class="error-msg">{aiErrorMsg}</div>
      {/if}
    {:else}
      <div class="empty-state">
        <div class="empty-icon">💬</div>
        <h2>Select a conversation</h2>
        <p>Choose from your existing conversations, or start a new one</p>
        <button class="cta-btn" on:click={() => (showNewMsgModal = true)}>
          📝 Start new conversation
        </button>
      </div>
    {/if}
  </div>

  <ManageParticipantsModal
    bind:show={showAddPeopleModal}
    title="Add People"
    isAddMode={true}
    on:confirm={(e) => addPeopleToChat(e.detail)}
  />

  <ManageParticipantsModal
    bind:show={showRemovePeopleModal}
    title="Remove People"
    isAddMode={false}
    participants={activeConv?.participants || []}
    on:confirm={(e) => removePeopleFromChat(e.detail)}
  />

  <NewMessageModal bind:show={showNewMsgModal} on:create={handleCreate} />

  <MessageSearchModal
    bind:show={showSearchModal}
    chatId={activeConv?.id || ""}
    on:messageSelected={handleMessageSelected}
  />
</div>

<style>
  *,
  *::before,
  *::after {
    box-sizing: border-box;
  }

  :root {
    --bg-primary: #0d1117;
    --bg-secondary: #161b22;
    --bg-tertiary: #21262d;
    --text-primary: #c9d1d9;
    --text-secondary: #f0f6fc;
    --accent-color: #1da1f2;
    --accent-hover: #0d8ae0;
    --border-color: #30363d;
    --danger-color: #f85149;
    --danger-hover: #e03e31;
    --warning-color: #ffd700;
  }

  .messages-page {
    display: grid;
    grid-template-columns: minmax(280px, 350px) 1fr;
    width: 100%;
    height: 100vh;
    overflow: hidden;
    background: var(--bg-primary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .msg-list {
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border-color);
    overflow-y: auto;
    min-width: 0;
    background: var(--bg-secondary);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
    position: sticky;
    top: 0;
    z-index: 10;
  }

  .header h2 {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--text-primary);
  }

  .header-btn {
    background: var(--accent-color);
    border: none;
    padding: 0.5rem;
    border-radius: 50%;
    cursor: pointer;
    font-size: 1.2rem;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
  }

  .header-btn:hover {
    background: var(--accent-hover);
    transform: scale(1.05);
  }

  .conversations-list {
    flex: 1;
    margin: 0;
    padding: 0;
    list-style: none;
    overflow-y: auto;
  }

  .conversation-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.5rem;
    cursor: pointer;
    transition: all 0.2s;
    border-bottom: 1px solid var(--border-color);
    position: relative;
  }

  .conversation-item:hover {
    background: var(--bg-tertiary);
  }

  .conversation-item:focus {
    outline: none;
    background: var(--bg-tertiary);
    box-shadow: inset 3px 0 0 var(--accent-color);
  }

  .conversation-item.selected {
    background: var(--bg-tertiary);
    border-right: 3px solid var(--accent-color);
  }

  .conversation-avatar {
    flex-shrink: 0;
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--border-color);
  }

  .conversation-info {
    flex: 1;
    min-width: 0;
  }

  .conversation-name {
    display: block;
    font-weight: 600;
    margin-bottom: 0.25rem;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .conversation-preview {
    margin: 0;
    font-size: 0.85rem;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .delete-btn {
    background: none;
    border: none;
    color: var(--danger-color);
    cursor: pointer;
    font-size: 1.2rem;
    padding: 0.5rem;
    border-radius: 50%;
    transition: all 0.2s;
    opacity: 0;
    transform: scale(0.8);
  }

  .conversation-item:hover .delete-btn {
    opacity: 1;
    transform: scale(1);
  }

  .delete-btn:hover {
    background: rgba(231, 76, 60, 0.1);
    color: var(--danger-hover);
  }

  .new-message-btn {
    margin: 1rem 1.5rem;
    padding: 0.75rem 1rem;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .new-message-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  .chat-window {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: var(--bg-primary);
  }

  .chat-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-secondary);
    flex-shrink: 0;
  }

  .chat-header-title h2 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 600;
    color: var(--text-primary);
  }

  .chat-header-actions {
    display: flex;
    gap: 0.5rem;
  }

  .header-action-btn {
    padding: 0.5rem 1rem;
    border: 1px solid var(--border-color);
    border-radius: 999px;
    cursor: pointer;
    font-size: 0.85rem;
    font-weight: 500;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .header-action-btn:hover {
    background: var(--bg-primary);
    border-color: var(--accent-color);
  }

  .search-btn:hover {
    background: rgba(29, 161, 242, 0.1);
    color: var(--accent-color);
  }

  .add-btn:hover {
    background: rgba(46, 204, 113, 0.1);
    color: #2ecc71;
  }

  .remove-btn:hover {
    background: rgba(231, 76, 60, 0.1);
    color: var(--danger-color);
  }

  .btn-icon {
    font-size: 1rem;
  }

  .messages-container {
    flex: 1;
    overflow-y: auto;
    padding: 1rem 1.5rem;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    background: var(--bg-primary);
  }

  .msg {
    position: relative;
    max-width: 70%;
    padding: 0.75rem 1rem;
    line-height: 1.4;
    word-break: break-word;
    border-radius: 1rem;
    transition: all 0.2s;
  }

  .msg.theirs {
    align-self: flex-start;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border-bottom-left-radius: 0.25rem;
    border: 1px solid var(--border-color);
  }

  .message-content {
    margin: 0;
    word-wrap: break-word;
    line-height: 1.4; /* Tambahkan line-height untuk readability */
  }

  /* Override RichText styles untuk chat messages */
  .message-content :global(.mention),
  .message-content :global(.hashtag) {
    color: inherit; /* Inherit warna dari parent message */
    text-decoration: underline;
    font-weight: 600;
  }

  /* Untuk message dari user lain (theirs) */
  .msg.theirs .message-content :global(.mention),
  .msg.theirs .message-content :global(.hashtag) {
    color: #58a6ff; /* Light blue untuk dark theme */
  }

  /* Untuk message dari user sendiri (mine) */
  .msg.mine .message-content :global(.mention),
  .msg.mine .message-content :global(.hashtag) {
    color: rgba(255, 255, 255, 0.9); /* Putih transparan */
    text-decoration: underline;
  }

  .message-content :global(.mention):hover,
  .message-content :global(.hashtag):hover {
    text-decoration: underline;
    opacity: 0.8;
  }
  .msg.mine {
    align-self: flex-end;
    background: var(--accent-color);
    color: white;
    border-bottom-right-radius: 0.25rem;
  }

  .message-content {
    margin: 0;
    word-wrap: break-word;
  }

  .media-container {
    margin-top: 0.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .media-image,
  .media-video {
    max-width: 250px;
    max-height: 200px;
    border-radius: 0.5rem;
    object-fit: cover;
    border: 1px solid var(--border-color);
  }

  .timestamp {
    position: absolute;
    bottom: -1.5rem;
    right: 0;
    font-size: 0.7rem;
    color: var(--text-secondary);
    opacity: 0.8;
  }

  .msg.mine .timestamp {
    color: var(--text-secondary);
  }

  .unsend-btn {
    display: none;
    position: absolute;
    top: -0.5rem;
    right: -0.5rem;
    background: var(--danger-color);
    border: none;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    color: white;
    font-size: 1rem;
    cursor: pointer;
    transition: all 0.2s;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  }

  .msg.mine:hover .unsend-btn {
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .unsend-btn:hover {
    background: var(--danger-hover);
    transform: scale(1.1);
  }

  .send-box {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.5rem;
    border-top: 1px solid var(--border-color);
    background: var(--bg-secondary);
    flex-shrink: 0;
  }

  .message-input {
    flex: 1;
    min-width: 0;
    padding: 0.75rem 1rem;
    border-radius: 999px;
    border: 1px solid var(--border-color);
    background: var(--bg-tertiary);
    color: var(--text-primary);
    font-size: 1rem;
    transition: all 0.2s;
  }

  .message-input:focus {
    outline: none;
    border-color: var(--accent-color);
    background: var(--bg-primary);
  }

  .message-input::placeholder {
    color: var(--text-secondary);
  }

  .file-input-label {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: var(--bg-tertiary);
    border: 1px solid var(--border-color);
    cursor: pointer;
    transition: all 0.2s;
  }

  .file-input-label:hover {
    background: var(--bg-primary);
    border-color: var(--accent-color);
  }

  .file-icon {
    font-size: 1.2rem;
    color: var(--text-secondary);
  }

  .file-input {
    display: none;
  }

  .send-btn {
    background: var(--accent-color);
    border: none;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    color: white;
    font-size: 1.5rem;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .send-btn:hover {
    background: var(--accent-hover);
    transform: scale(1.05);
  }

  .empty-state {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    text-align: center;
    padding: 2rem;
    background: var(--bg-primary);
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1rem;
    opacity: 0.7;
  }

  .empty-state h2 {
    margin: 0 0 0.5rem 0;
    font-size: 1.5rem;
    color: var(--text-primary);
  }

  .empty-state p {
    margin: 0 0 1.5rem 0;
    color: var(--text-secondary);
    font-size: 1rem;
  }

  .cta-btn {
    background: var(--accent-color);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .cta-btn:hover {
    background: var(--accent-hover);
    transform: translateY(-1px);
  }

  /* Add highlight effect for searched messages */
  .msg.highlighted {
    background: var(--warning-color) !important;
    color: var(--bg-primary) !important;
    animation: highlight 3s ease-out;
  }

  @keyframes highlight {
    0% {
      background: var(--warning-color) !important;
    }
    100% {
      background: var(--warning-color) !important;
    }
  }

  .msg.highlighted .timestamp {
    color: var(--bg-primary) !important;
    opacity: 0.8;
  }

  .error-msg {
    padding: 0.75rem 1.5rem;
    background: rgba(231, 76, 60, 0.1);
    color: var(--danger-color);
    border-radius: 0;
    margin: 0;
    font-size: 0.9rem;
    border-top: 1px solid var(--danger-color);
    text-align: center;
  }

  @media (max-width: 768px) {
    .messages-page {
      grid-template-columns: 1fr;
    }

    .msg-list {
      display: none;
    }

    .chat-header {
      padding: 1rem;
    }

    .chat-header-actions {
      gap: 0.25rem;
    }

    .btn-text {
      display: none;
    }

    .header-action-btn {
      padding: 0.5rem;
      width: 40px;
      height: 40px;
      border-radius: 50%;
    }

    .messages-container {
      padding: 1rem;
    }

    .msg {
      max-width: 85%;
    }

    .send-box {
      padding: 1rem;
    }
  }

  @media (max-width: 1024px) and (min-width: 769px) {
    .messages-page {
      grid-template-columns: 80px 1fr;
    }

    .conversation-info {
      display: none;
    }

    .header h2,
    .new-message-btn .btn-text {
      display: none;
    }

    .new-message-btn {
      width: 48px;
      height: 48px;
      border-radius: 50%;
      padding: 0;
    }

    .conversation-item {
      padding: 1rem 0.5rem;
      justify-content: center;
    }

    .conversation-avatar {
      width: 40px;
      height: 40px;
    }
  }
</style>
