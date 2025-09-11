<template>
  <div class="overflow-x-auto w-full">
    <table class="min-w-full border border-gray-300">
      <thead class="bg-gray-100">
        <tr>
          <th class="px-4 py-2 border text-left">Localization</th>
          <th class="px-4 py-2 border text-left">Android</th>
          <th class="px-4 py-2 border text-left">iOS</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in groupedRows" :key="row.localization" class="hover:bg-gray-50">
          <td class="px-4 py-2 border align-top">{{ row.localization }}</td>

          <!-- Android cell (inline) -->
          <td class="px-4 py-2 border align-top">
            <div class="flex flex-wrap gap-3">
              <div
                v-for="type of ['banner','interstitial','rewarded']"
                :key="'android-inline-'+type"
                class="flex items-center gap-2 bg-white border rounded px-3 py-2 shadow-sm min-w-[140px]"
              >
                <div class="flex-1">
                  <a
                    href="#"
                    class="text-sm font-medium text-blue-600 hover:underline block"
                    @click.prevent="$emit('openModal', { files: row.android[type] || [], localization: row.localization, adType: capitalize(type), platform: 'Android' })"
                  >
                    {{ capitalize(type) }}
                    <span v-if="(row.android[type] || []).length > 1" class="text-xs text-gray-500"> ({{ (row.android[type] || []).length }})</span>
                  </a>
                  <div class="text-xs text-gray-600 mt-0.5">
                    {{ aggregateSize(row.android[type] || []) }}
                  </div>
                </div>
              </div>
            </div>
          </td>

          <!-- iOS cell (inline) -->
          <td class="px-4 py-2 border align-top">
            <div class="flex flex-wrap gap-3">
              <div
                v-for="type of ['banner','interstitial','rewarded']"
                :key="'ios-inline-'+type"
                class="flex items-center gap-2 bg-white border rounded px-3 py-2 shadow-sm min-w-[140px]"
              >
                <div class="flex-1">
                  <a
                    href="#"
                    class="text-sm font-medium text-blue-600 hover:underline block"
                    @click.prevent="$emit('openModal', { files: row.ios[type] || [], localization: row.localization, adType: capitalize(type), platform: 'iOS' })"
                  >
                    {{ capitalize(type) }}
                    <span v-if="(row.ios[type] || []).length > 1" class="text-xs text-gray-500"> ({{ (row.ios[type] || []).length }})</span>
                  </a>
                  <div class="text-xs text-gray-600 mt-0.5">
                    {{ aggregateSize(row.ios[type] || []) }}
                  </div>
                </div>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script>
export default {
  name: "AssetTable",
  props: {
    assets: {
      type: Array,
      required: true
    }
  },
  computed: {
    // собираем строки вида { localization, android: {banner, interstitial, rewarded}, ios: {...} }
    groupedRows() {
      const map = {};
      for (const a of this.assets) {
        const loc = a.localization || "—";
        if (!map[loc]) {
          map[loc] = {
            localization: loc,
            android: { banner: [], interstitial: [], rewarded: [] },
            ios: { banner: [], interstitial: [], rewarded: [] }
          };
        }
        const platform = (a.platform || "").toLowerCase();
        if (platform === "android") {
          map[loc].android.banner = a.banner || [];
          map[loc].android.interstitial = a.interstitial || [];
          map[loc].android.rewarded = a.rewarded || [];
        } else if (platform === "ios" || platform === "iOS") {
          map[loc].ios.banner = a.banner || [];
          map[loc].ios.interstitial = a.interstitial || [];
          map[loc].ios.rewarded = a.rewarded || [];
        }
      }
      return Object.values(map);
    }
  },
  methods: {
    capitalize(s) {
      if (!s) return s;
      return s.charAt(0).toUpperCase() + s.slice(1);
    },
    // суммируем sizeMb для списка файлов и форматируем
    aggregateSize(files) {
      if (!files || files.length === 0) return "0 MB";
      const total = files.reduce((sum, f) => sum + (f.sizeMb || 0), 0);
      if (total < 0.001) return "0 MB";
      if (total < 1) return `${(total * 1024).toFixed(1)} KB`;
      return `${total.toFixed(2)} MB`;
    }
  }
};
</script>

<style scoped>
a { cursor: pointer; }
td { vertical-align: top; }
/* адаптивность: для очень узких экранов карточки будут переноситься в колонки */
@media (max-width: 640px) {
  .min-w-\[140px\] { min-width: 120px; }
}
</style>






















































