<script setup lang="ts">
import { onMounted, onUnmounted, ref, shallowRef, watch, markRaw } from 'vue';
import { useTrackingStore } from '@/stores/tracking';
import 'leaflet/dist/leaflet.css';
import L from 'leaflet';

const mapContainer = ref<HTMLElement | null>(null);
const map = shallowRef<L.Map | null>(null);
const markers = shallowRef<Record<string, L.Marker>>({});
const trackingStore = useTrackingStore();

// Fix leaflet default icon path issues
delete (L.Icon.Default.prototype as any)._getIconUrl;
L.Icon.Default.mergeOptions({
  iconRetinaUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
  iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon.png',
  shadowUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-shadow.png',
});

const carIcon = L.divIcon({
  className: 'custom-div-icon',
  html: `<div style="background-color: #3b82f6; width: 14px; height: 14px; border-radius: 50%; border: 2px solid white; box-shadow: 0 0 4px rgba(0,0,0,0.5);"></div>`,
  iconSize: [14, 14],
  iconAnchor: [7, 7]
});

onMounted(() => {
  if (mapContainer.value) {
    const leafletMap = L.map(mapContainer.value).setView([-7.2575, 112.7521], 13);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap contributors'
    }).addTo(leafletMap);
    map.value = markRaw(leafletMap);
  }

  trackingStore.initWebSocket();
});

watch(() => trackingStore.activeVehicles, (newVehicles) => {
  if (!map.value) return;

  Object.values(newVehicles).forEach((vehicle) => {
    const latLng: [number, number] = [vehicle.latitude, vehicle.longitude];

    if (markers.value[vehicle.vehicle_uuid]) {
      // Update existing marker
      markers.value[vehicle.vehicle_uuid].setLatLng(latLng);
      markers.value[vehicle.vehicle_uuid].setPopupContent(`
        <div class="p-2">
          <h3 class="font-bold">${vehicle.plate_number}</h3>
          <p>Speed: ${vehicle.speed.toFixed(1)} km/h</p>
          <p>Status: ${vehicle.status}</p>
          <p>Fuel: ${vehicle.fuel.toFixed(1)}%</p>
        </div>
      `);
    } else {
      // Create new marker
      const marker = L.marker(latLng, { icon: carIcon })
        .bindPopup(`
          <div class="p-2">
            <h3 class="font-bold">${vehicle.plate_number}</h3>
            <p>Speed: ${vehicle.speed.toFixed(1)} km/h</p>
            <p>Status: ${vehicle.status}</p>
            <p>Fuel: ${vehicle.fuel.toFixed(1)}%</p>
          </div>
        `)
        .addTo(map.value as L.Map);
      
      const newMarkers = { ...markers.value };
      newMarkers[vehicle.vehicle_uuid] = markRaw(marker);
      markers.value = newMarkers;
    }
  });
}, { deep: true });

onUnmounted(() => {
  if (map.value) {
    map.value.remove();
  }
});
</script>

<template>
  <div class="flex flex-col h-full w-full relative">
    <!-- Overlay stats -->
    <div class="absolute top-4 left-4 z-[1000] bg-white/90 backdrop-blur-sm p-4 rounded-xl shadow-lg border border-gray-100 min-w-[200px]">
      <h2 class="text-lg font-bold text-gray-800 mb-2">Live Fleet</h2>
      <div class="flex justify-between items-center mb-1">
        <span class="text-sm text-gray-500">Active Vehicles</span>
        <span class="font-semibold text-blue-600">{{ Object.keys(trackingStore.activeVehicles).length }}</span>
      </div>
      <div class="flex justify-between items-center">
        <span class="text-sm text-gray-500">System Status</span>
        <span class="flex items-center gap-1 text-sm font-medium text-emerald-600">
          <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
          Live
        </span>
      </div>
    </div>

    <!-- Map Container -->
    <div ref="mapContainer" class="flex-1 w-full rounded-xl border border-gray-200 overflow-hidden shadow-sm z-0"></div>
  </div>
</template>

<style scoped>
.custom-div-icon {
  background: transparent;
  border: none;
}
</style>
