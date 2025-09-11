<template>
  <div class="p-4">
  <h1 class="text-2xl font-bold mb-4">Crosspromo Assets</h1>
    <div class="mb-4 flex gap-2">
      <input v-model="filters.storeCode" placeholder="StoreCode" class="border px-2 py-1 rounded" />
      <input v-model="filters.platform" placeholder="Platform (Android/iOS opt)" class="border px-2 py-1 rounded" />
      <input v-model="filters.appId" placeholder="AppId (opt)" class="border px-2 py-1 rounded" />
      <button @click="fetchAssets" class="px-3 py-1 bg-blue-600 text-white rounded">Load</button>
    </div>

    <AssetTable :assets="assets" @openModal="onOpenModal" />

    <AssetModal
      :files="modal.files"
      :localization="modal.localization"
      :adType="modal.adType"
      :platform="modal.platform"
      :visible="modal.visible"
      @close="modal.visible = false"
    />
  </div>
</template>

<script>
import AssetTable from './components/AssetTable.vue';
import AssetModal from './components/AssetModal.vue';

export default {
  name: "App",
  components: { AssetTable, AssetModal },
  data() {
    return {
      assets: [],
      filters: { storeCode: 'RUS', platform: '', appId: '' },
      modal: { visible: false, files: [], localization: '', adType: '', platform: '' },
    };
  },
  methods: {
    async fetchAssets() {
      const params = new URLSearchParams();
      if (this.filters.storeCode) params.append('storeCode', this.filters.storeCode);
      if (this.filters.platform) params.append('platform', this.filters.platform);
      if (this.filters.appId) params.append('appId', this.filters.appId);

      const res = await fetch(`/api/assets?${params.toString()}`);
      this.assets = await res.json();
    },
    onOpenModal({ files, localization, adType, platform }) {
      this.modal.files = files || [];
      this.modal.localization = localization || '';
      this.modal.adType = adType || '';
      this.modal.platform = platform || '';
      this.modal.visible = true;
    },
  },
  mounted() {
    this.fetchAssets();
  }
};
</script>
































