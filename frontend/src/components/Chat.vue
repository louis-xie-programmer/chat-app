<template>
  <div class="flex h-screen bg-gray-50">
    <!-- Sidebar -->
    <aside class="w-72 bg-white border-r border-gray-200 flex flex-col shadow-lg">
      <div class="p-4 border-b border-gray-200">
        <div class="text-xl font-bold">Chat App</div>
        <div class="text-sm text-gray-500 mt-1">Golang + Wails + Vue3</div>
      </div>

      <div class="p-3">
        <input v-model="username" placeholder="输入用户名" class="w-full mt-2 p-3.5 border border-gray-300 rounded-xl focus:ring-2 focus:ring-indigo-400 focus:border-indigo-500 transition-all duration-200" />
      </div>

      <div class="p-3">
        <div class="flex items-center justify-between">
          <div class="text-sm font-semibold">房间</div>
          <button @click="createRoomPrompt" class="text-xs text-blue-600">新建</button>
        </div>
        <ul class="mt-2 space-y-1">
          <li v-for="r in rooms" :key="r" @click="switchRoom(r)"
              :class="['px-4 py-3 rounded-xl cursor-pointer transition-all duration-200', r===room? 'bg-indigo-600 text-white font-semibold shadow-md' : 'hover:bg-gray-50 hover:shadow-sm' ]">
            {{ r }}
          </li>
        </ul>
      </div>

      <div class="p-3 mt-auto border-t border-gray-200">
        <div class="text-sm font-semibold mb-2">在线用户</div>
        <ul class="text-sm text-gray-700 space-y-1 font-medium">
          <li v-for="u in onlineUsers" :key="u" class="py-1.5 px-3 rounded-lg hover:bg-gray-50 flex items-center transition-all duration-200">
            <div class="w-2 h-2 bg-green-500 rounded-full mr-2"></div>
            {{ u }}
          </li>
          <li v-if="onlineUsers.length===0" class="text-gray-400">暂无用户</li>
        </ul>
      </div>
    </aside>

    <!-- Main -->
    <div class="flex-1 flex flex-col">
      <!-- message list -->
      <div ref="msgContainer" class="flex-1 overflow-auto p-6 bg-gradient-to-b from-white to-gray-50">
        <div v-for="m in messages" :key="m.id" class="mb-4 flex" :class="m.username===username ? 'justify-end' : 'justify-start'">
          <div :class="['max-w-[60%] p-4 rounded-2xl shadow-md', m.username===username ? 'bg-gradient-to-r from-indigo-500 to-indigo-600 text-white' : 'bg-white border border-gray-200 shadow-sm']">
            <div class="flex items-center justify-between">
              <div class="text-sm font-medium">{{ m.username }}</div>
              <div class="text-xs text-gray-200" v-if="m.username===username">{{ formatTime(m.timestamp) }}</div>
            </div>
            <div class="mt-2">
              <template v-if="m.type==='text'">
                <div class="whitespace-pre-wrap">{{ m.content }}</div>
              </template>
              <template v-else-if="m.type==='emoji'">
                <div class="text-2xl">{{ m.content }}</div>
              </template>
              <template v-else-if="m.type==='image'">
                <img :src="m.content" class="w-48 h-48 object-cover rounded cursor-pointer" @click="viewImage(m.content)" />
              </template>
              <template v-else-if="m.type==='recall'">
                <div class="italic text-sm text-gray-400">消息已撤回</div>
              </template>
            </div>
            <div class="text-xs text-gray-400 mt-1" v-if="m.username!==username">{{ formatTime(m.timestamp) }}</div>
          </div>
        </div>
      </div>

      <!-- input area -->
      <div class="p-4 bg-white border-t border-gray-200">
        <div class="flex items-start gap-3">
          <textarea v-model="newMessage" @keydown.enter.prevent="onEnter" rows="4"
                    class="flex-1 p-4 border border-gray-300 rounded-2xl resize-none focus:outline-none focus:ring-2 focus:ring-indigo-400 focus:border-indigo-500 transition-all duration-200 placeholder:text-gray-400"
                    placeholder="输入消息，Shift+Enter换行，Enter发送"></textarea>

          <div class="flex flex-col gap-2">
            <div>
              <input ref="fileInput" type="file" class="hidden" accept="image/*" @change="sendImage" />
              <button @click="$refs.fileInput.click()" class="px-3 py-1 bg-gray-100 rounded">图片...</button>
            </div>
            <div>
              <div class="flex gap-1">
                <span v-for="e in emojis" :key="e" @click="sendEmoji(e)" class="cursor-pointer">{{ e }}</span>
              </div>
            </div>
            <div>
              <button @click="sendMessage" class="px-5 py-2.5 bg-gradient-to-r from-indigo-600 to-indigo-700 hover:from-indigo-700 hover:to-indigo-800 text-white rounded-xl font-medium transition-all duration-200 shadow-md hover:shadow-lg transform hover:-translate-y-0.5">
                发送
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- image preview modal -->
  <div v-if="previewImage" class="fixed inset-0 bg-black/80 flex items-center justify-center z-50 transition-opacity duration-300 backdrop-blur-sm" @click="previewImage=null">
    <img :src="previewImage" class="max-w-6xl max-h-[90vh] rounded-2xl shadow-2xl transform hover:scale-105 transition-all duration-300 cursor-pointer border-4 border-white/20" />
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'

const username = ref('')
const room = ref('general')
const rooms = ref(['general'])
const messages = ref([])
const onlineUsers = ref([])
const newMessage = ref('')
const emojis = ['😀','😂','😍','👍','🎉','❤️','😎','🙌','🔥']
const previewImage = ref(null)

let ws = null
const msgContainer = ref(null)

// helper: call Wails backend
const backend = window.backend?.ChatService || window.backend?.chatService || window.backend?.Chat // try multiple names

async function loadRooms() {
  try {
    const rs = await window.backend?.ChatService?.GetRooms?.() ?? await window.backend?.GetRooms?.()
    if (rs && rs.length) rooms.value = rs
  } catch (e) {
    console.warn('loadRooms err', e)
  }
}

async function loadMessages() {
  if (!room.value) return
  try {
    const res = await window.backend?.ChatService?.GetMessages?.(room.value, 1000)
    messages.value = (res || []).map(m => normalizeMessage(m))
    scrollBottom()
  } catch (e) {
    console.warn('get messages err', e)
  }
}

function normalizeMessage(m) {
  // ensure fields
  return {
    id: m.id || m.ID || 0,
    username: m.username || m.Username || 'unknown',
    room: m.room || m.Room || room.value,
    type: m.type || m.Type || 'text',
    content: m.content || m.Content || '',
    timestamp: m.timestamp || m.Timestamp || new Date().toISOString()
  }
}

function connectWS() {
  const name = username.value || ('Guest' + Math.floor(Math.random()*1000))
  const wsUrl = `ws://localhost:8081/ws?name=${encodeURIComponent(name)}&room=${encodeURIComponent(room.value)}`
  ws = new WebSocket(wsUrl)
  ws.onopen = () => {
    fetchOnlineUsers()
  }
  ws.onmessage = (e) => {
    try {
      const msg = JSON.parse(e.data)
      const nm = normalizeMessage(msg)
      // room filter: server already filters by room, but double check
      if (!nm.room || nm.room === room.value) {
        messages.value.push(nm)
        nextTick(scrollBottom)
      }
    } catch (err) {
      console.warn('ws parse err', err)
    }
  }
  ws.onclose = () => {
    // try reconnect later?
    setTimeout(() => connectWS(), 1000)
  }
}

function sendMessage() {
  if (!username.value) {
    alert('请输入用户名')
    return
  }
  if (!newMessage.value.trim()) return
  const payload = {
    username: username.value,
    room: room.value,
    type: 'text',
    content: newMessage.value,
    timestamp: new Date().toISOString()
  }
  ws?.send(JSON.stringify(payload))
  newMessage.value = ''
}

function sendEmoji(e) {
  if (!username.value) {
    alert('请输入用户名')
    return
  }
  const payload = {
    username: username.value,
    room: room.value,
    type: 'emoji',
    content: e,
    timestamp: new Date().toISOString()
  }
  ws?.send(JSON.stringify(payload))
}

function sendImage(ev) {
  if (!username.value) { alert('请输入用户名'); return }
  const file = ev.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    const payload = {
      username: username.value,
      room: room.value,
      type: 'image',
      content: reader.result, // data URL
      timestamp: new Date().toISOString()
    }
    ws?.send(JSON.stringify(payload))
  }
  reader.readAsDataURL(file)
}

function viewImage(src) {
  previewImage.value = src
}

function onEnter(e) {
  if (e.shiftKey) {
    newMessage.value += '\n'
    return
  }
  sendMessage()
}

function scrollBottom() {
  if (!msgContainer.value) return
  msgContainer.value.scrollTop = msgContainer.value.scrollHeight + 100
}

async function fetchOnlineUsers() {
  try {
    const res = await window.backend?.ChatService?.GetOnlineUsers?.(room.value) ?? []
    onlineUsers.value = res || []
  } catch (e) {
    console.warn('online users err', e)
  }
}

async function switchRoom(r) {
  room.value = r
  messages.value = []
  // close & reopen ws with new room param
  try { ws?.close() } catch {}
  await loadMessages()
  connectWS()
  fetchOnlineUsers()
}

function createRoomPrompt() {
  const name = prompt('输入新房间名')
  if (!name) return
  window.backend?.ChatService?.CreateRoom?.(name).then(() => {
    loadRooms()
  }).catch(e => console.warn(e))
}

function formatTime(ts) {
  try {
    const d = new Date(ts)
    return d.toLocaleTimeString()
  } catch {
    return ts
  }
}

onMounted(async () => {
  await loadRooms()
  await loadMessages()
  connectWS()
  // poll online users
  setInterval(fetchOnlineUsers, 3000)
})
</script>
