<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useQSLStore } from '../stores/qsl'
import { useAuthStore } from '../stores/auth'
import { useRouter } from 'vue-router'

const qslStore = useQSLStore()
const authStore = useAuthStore()
const router = useRouter()
const showAddModal = ref(false)

// New record form data
const newRecord = ref({
  call_sign: '',
  date: new Date().toISOString().slice(0, 16), // Use datetime-local format for the input
  frequency: 0.0,
  mode: 'SSB',
  rst_sent: '59',
  rst_received: '59',
  notes: '',
})

const editRecord = ref<null | any>(null)

onMounted(() => {
  // Check if authenticated
  if (!authStore.isAuthenticated) {
    router.push('/login')
    return
  }
  
  // Fetch initial records
  qslStore.fetchRecords()
})

const handleAddRecord = async () => {
  // Convert date to full ISO format with time before sending
  const recordData = {
    ...newRecord.value,
    date: new Date(newRecord.value.date).toISOString() // Convert to full ISO format including time
  }
  const success = await qslStore.addRecord(recordData)
  if (success) {
    showAddModal.value = false
    newRecord.value = {
      call_sign: '',
      date: (new Date().toISOString().slice(0, 16) as string), // Consistent with initial value - datetime-local format
      frequency: 0.0,
      mode: 'SSB',
      rst_sent: '59',
      rst_received: '59',
      notes: '',
    }
  }
}

const handleEditRecord = (record: any) => {
  editRecord.value = {
    ...record,
    date: new Date(record.date).toISOString().slice(0, 16), // Format to YYYY-MM-DDTHH:MM for datetime-local input
  }
}

const handleUpdateRecord = async () => {
  if (!editRecord.value) return

  // Convert datetime-local format to full ISO format before sending
  const recordData = {
    ...editRecord.value,
    date: new Date(editRecord.value.date).toISOString() // Convert back to full ISO format including time
  }

  const success = await qslStore.updateRecord(recordData)
  if (success) {
    editRecord.value = null
  }
}

const handleDeleteRecord = async (recordId: number | undefined) => {
  if (!recordId) {
    console.error('Record ID is undefined');
    return;
  }
  if (confirm('Are you sure you want to delete this record?')) {
    await qslStore.deleteRecord(recordId)
  }
}
</script>

<template>
  <div style="width: 100%; padding: 0;">
    <h1>QSL Records</h1>

    <div style="margin-bottom: 2rem;">
      <button
        @click="showAddModal = true"
        style="padding: 0.75rem; background-color: #27ae60; color: white; border: none; border-radius: 4px; cursor: pointer;"
      >
        + Add New Record
      </button>
    </div>

    <div v-if="qslStore.loading" style="text-align: center; padding: 2rem;">
      Loading...
    </div>

    <table v-else style="width: 100%; border-collapse: collapse; table-layout: fixed;">
      <thead>
        <tr style="background-color: #f5f5f5;">
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Call Sign</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Date</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Frequency</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Mode</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">RST Sent</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">RST Received</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Notes</th>
          <th style="padding: 1rem; text-align: left; border-bottom: 1px solid #ddd;">Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="record in qslStore.records" :key="record.id" style="border-bottom: 1px solid #ddd;">
          <td style="padding: 1rem;">{{ record.call_sign }}</td>
          <td style="padding: 1rem;">{{ new Date(record.date).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai' }) }}</td>
          <td style="padding: 1rem;">{{ record.frequency }}</td>
          <td style="padding: 1rem;">{{ record.mode }}</td>
          <td style="padding: 1rem;">{{ record.rst_sent }}</td>
          <td style="padding: 1rem;">{{ record.rst_received }}</td>
          <td style="padding: 1rem;">{{ record.notes }}</td>
          <td style="padding: 1rem;">
            <button
              @click="handleEditRecord(record)"
              style="margin-right: 0.5rem; padding: 0.5rem; background-color: #3498db; color: white; border: none; border-radius: 4px; cursor: pointer;"
            >
              Edit
            </button>
            <button
              v-if="record.id"
              @click="handleDeleteRecord(record.id)"
              style="padding: 0.5rem; background-color: #e74c3c; color: white; border: none; border-radius: 4px; cursor: pointer;"
            >
              Delete
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Add Record Modal -->
    <div
      v-if="showAddModal"
      style="position: fixed; top: 0; left: 0; width: 100%; height: 100%; background-color: rgba(0, 0, 0, 0.5); display: flex; justify-content: center; align-items: center;"
    >
      <div style="background-color: white; padding: 2rem; border-radius: 8px; width: 90%; max-width: 600px;">
        <h2>Add New QSL Record</h2>
        
        <form @submit.prevent="handleAddRecord" style="margin-top: 1rem;">
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Call Sign</label>
            <input v-model="newRecord.call_sign" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Date Time</label>
            <div style="display: flex; gap: 0.5rem;">
              <input v-model="newRecord.date" type="datetime-local" required style="flex: 1; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
              <button
                type="button"
                @click="newRecord.date = new Date().toISOString().slice(0, 16)"
                style="padding: 0.75rem 1rem; background-color: #27ae60; color: white; border: none; border-radius: 4px; cursor: pointer;"
              >
                当前时间
              </button>
            </div>
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Frequency</label>
            <input v-model.number="newRecord.frequency" type="number" step="0.001" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Mode</label>
            <input v-model="newRecord.mode" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">RST Sent</label>
            <input v-model="newRecord.rst_sent" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">RST Received</label>
            <input v-model="newRecord.rst_received" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Notes</label>
            <textarea v-model="newRecord.notes" style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" rows="3"></textarea>
          </div>
          
          <div style="display: flex; justify-content: flex-end;">
            <button
              @click="showAddModal = false"
              type="button"
              style="margin-right: 1rem; padding: 0.75rem 1.5rem; background-color: #ddd; color: black; border: none; border-radius: 4px; cursor: pointer;"
            >
              Cancel
            </button>
            <button
              type="submit"
              style="padding: 0.75rem 1.5rem; background-color: #27ae60; color: white; border: none; border-radius: 4px; cursor: pointer;"
            >
              Add
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Edit Record Modal -->
    <div
      v-if="editRecord"
      style="position: fixed; top: 0; left: 0; width: 100%; height: 100%; background-color: rgba(0, 0, 0, 0.5); display: flex; justify-content: center; align-items: center;"
    >
      <div style="background-color: white; padding: 2rem; border-radius: 8px; width: 90%; max-width: 600px;">
        <h2>Edit QSL Record</h2>
        
        <form @submit.prevent="handleUpdateRecord" style="margin-top: 1rem;">
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Call Sign</label>
            <input v-model="editRecord.call_sign" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Date Time</label>
            <div style="display: flex; gap: 0.5rem;">
              <input v-model="editRecord.date" type="datetime-local" required style="flex: 1; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
              <button
                type="button"
                @click="editRecord && (editRecord.date = new Date().toISOString().slice(0, 16))"
                style="padding: 0.75rem 1rem; background-color: #27ae60; color: white; border: none; border-radius: 4px; cursor: pointer;"
              >
                Current Time
              </button>
            </div>
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Frequency</label>
            <input v-model.number="editRecord.frequency" type="number" step="0.01" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Mode</label>
            <input v-model="editRecord.mode" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">RST Sent</label>
            <input v-model="editRecord.rst_sent" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">RST Received</label>
            <input v-model="editRecord.rst_received" type="text" required style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" />
          </div>
          
          <div style="margin-bottom: 1rem;">
            <label style="display: block; margin-bottom: 0.5rem;">Notes</label>
            <textarea v-model="editRecord.notes" style="width: 100%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px;" rows="3"></textarea>
          </div>
          
          <div style="display: flex; justify-content: flex-end;">
            <button
              @click="editRecord = null"
              type="button"
              style="margin-right: 1rem; padding: 0.75rem 1.5rem; background-color: #ddd; color: black; border: none; border-radius: 4px; cursor: pointer;"
            >
              Cancel
            </button>
            <button
              type="submit"
              style="padding: 0.75rem 1.5rem; background-color: #3498db; color: white; border: none; border-radius: 4px; cursor: pointer;"
            >
              Update
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
