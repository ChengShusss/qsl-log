import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { useAuthStore } from './auth'

interface QSLRecord {
  id: number
  user_id: number
  call_sign: string
  date: string
  frequency: number
  mode: string
  rst_sent: string
  rst_received: string
  notes: string
  created_at: string
  updated_at: string
}

export const useQSLStore = defineStore('qsl', () => {
  const records = ref<QSLRecord[]>([])
  const loading = ref(false)
  const authStore = useAuthStore()

  const getHeaders = () => {
    return {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${authStore.accessToken}`,
    }
  }

  const fetchRecords = async () => {
    loading.value = true
    try {
      const response = await fetch(`${import.meta.env.VITE_API_BASE_URL}/api/qsl`, {
        method: 'GET',
        headers: getHeaders(),
      })

      if (response.status === 401) {
        // Handle unauthorized - refresh token or redirect to login
        authStore.clearToken()
        return false
      }

      if (response.ok) {
        const data = await response.json()
        records.value = data
      }
      return true
    } catch (error) {
      console.error('Failed to fetch records:', error)
      return false
    } finally {
      loading.value = false
    }
  }

  const addRecord = async (recordData: Omit<QSLRecord, 'id' | 'created_at' | 'updated_at' | 'user_id'>) => {
    try {
      const response = await fetch(`${import.meta.env.VITE_API_BASE_URL}/api/qsl`, {
        method: 'POST',
        headers: getHeaders(),
        body: JSON.stringify(recordData),
      })

      if (response.status === 401) {
        authStore.clearToken()
        return false
      }

      if (response.ok) {
        const newRecord = await response.json()
        records.value.push(newRecord)
        return true
      }
      return false
    } catch (error) {
      console.error('Failed to add record:', error)
      return false
    }
  }

  const updateRecord = async (recordData: QSLRecord) => {
    try {
      const response = await fetch(`${import.meta.env.VITE_API_BASE_URL}/api/qsl/${recordData.id}`, {
        method: 'PUT',
        headers: getHeaders(),
        body: JSON.stringify(recordData),
      })

      if (response.status === 401) {
        authStore.clearToken()
        return false
      }

      if (response.ok) {
        const updatedRecord = await response.json()
        const index = records.value.findIndex(record => record.id === updatedRecord.id)
        if (index !== -1) {
          records.value[index] = updatedRecord
        }
        return true
      }
      return false
    } catch (error) {
      console.error('Failed to update record:', error)
      return false
    }
  }

  const deleteRecord = async (recordId: number | undefined) => {
    if (!recordId) {
      console.error('Record ID is undefined');
      return false;
    }
    try {
      const response = await fetch(`${import.meta.env.VITE_API_BASE_URL}/api/qsl/${recordId}`, {
        method: 'DELETE',
        headers: getHeaders(),
      })

      if (response.status === 401) {
        authStore.clearToken()
        return false
      }

      if (response.ok) {
        records.value = records.value.filter(record => record.id !== recordId)
        return true
      }
      return false
    } catch (error) {
      console.error('Failed to delete record:', error)
      return false
    }
  }

  return {
    records,
    loading,
    fetchRecords,
    addRecord,
    updateRecord,
    deleteRecord
  }
})
