import { defineStore } from 'pinia';
import { ref } from 'vue';
import { wsService } from '@/services/websocket';

export interface VehicleTrackingData {
  vehicle_uuid: string;
  plate_number: string;
  latitude: number;
  longitude: number;
  speed: number;
  heading: number;
  fuel: number;
  engine_status: boolean;
  status: string;
  tracked_at: string;
}

export const useTrackingStore = defineStore('tracking', () => {
  const activeVehicles = ref<Record<string, VehicleTrackingData>>({});
  const isConnected = ref(false);

  function initWebSocket() {
    wsService.connect();
    wsService.onMessage((data: VehicleTrackingData) => {
      if (data && data.vehicle_uuid) {
        activeVehicles.value[data.vehicle_uuid] = data;
      }
    });
  }

  return { activeVehicles, isConnected, initWebSocket };
});
