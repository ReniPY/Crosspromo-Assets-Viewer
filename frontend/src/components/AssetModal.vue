<template>
  <div v-if="visible" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50" @click.self="close">
    <div class="bg-white p-6 rounded-lg max-w-4xl w-full overflow-y-auto max-h-[85vh]">
      <div class="flex justify-between items-start mb-4">
        <div>
          <h3 class="text-xl font-semibold">
            {{ localization }} – {{ platform }} – {{ adType }}
          </h3>
          <p class="text-sm text-gray-600">{{ files.length }} file(s)</p>
        </div>
        <button @click="close" class="text-gray-600 hover:text-gray-800">Close ✕</button>
      </div>

      <div v-for="(file, idx) in files" :key="file.url" class="mb-6 pb-4 border-b last:border-b-0">
        <div class="flex items-center justify-between mb-2">
          <div class="text-sm font-medium">
            {{ file.adType }} {{ file.title ? `- ${file.title}` : '' }}
          </div>
          <div class="text-xs text-gray-600">{{ prettySize(file.sizeMb) }}</div>
        </div>

        <div v-if="isImage(file.url)" class="mt-2">
          <img :src="file.url" alt="preview" class="w-full max-h-[360px] object-contain rounded" />
        </div>

        <div v-else-if="isVideo(file.url)" class="mt-2">
          <video controls :src="file.url" class="w-full max-h-[480px] rounded" />
        </div>

        <div v-else class="mt-2">
          <a :href="file.url" target="_blank" rel="noopener" class="text-blue-600 hover:underline">
            Открыть файл
          </a>
        </div>
      </div>

      <div class="flex justify-end">
        <button @click="close" class="mt-2 px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700">Close</button>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: "AssetModal",
  props: {
    files: { type: Array, required: true },
    localization: { type: String, default: "" },
    adType: { type: String, default: "" },
    platform: { type: String, default: "" },
    visible: { type: Boolean, required: true }
  },
  methods: {
    close() {
      this.$emit("close");
    },
    isImage(url) {
      return /\.(png|jpg|jpeg|gif|svg|webp)$/i.test(url);
    },
    isVideo(url) {
      return /\.(mp4|webm|ogg)$/i.test(url);
    },
    prettySize(sizeMb) {
      if (sizeMb === null || sizeMb === undefined) return "—";
      if (sizeMb < 0.001) return "0 MB";
      if (sizeMb < 1) return `${(sizeMb * 1024).toFixed(1)} KB`;
      return `${sizeMb.toFixed(2)} MB`;
    }
  }
};
</script>

<style scoped>
img, video { max-height: 480px; object-fit: contain; }
</style>














