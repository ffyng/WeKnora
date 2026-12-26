<template>
  <t-dialog
    :visible="visible"
    :header="header"
    width="420px"
    :footer="false"
    placement="center"
    @update:visible="(val: boolean) => emit('update:visible', val)"
  >
    <div class="folder-move-dialog">
      <FolderPickerMenu
        :options="options"
        :current-path="currentParentPath"
        @confirm="onPick"
        @create="onPick"
      />
    </div>
  </t-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import FolderPickerMenu, { type FolderOption } from './FolderPickerMenu.vue'

const props = defineProps<{
  visible: boolean
  options: FolderOption[]
  fromPath: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'confirm', targetPath: string): void
}>()

const { t } = useI18n()

const header = computed(() => `${t('knowledgeBase.moveToFolder.action')}：${props.fromPath}`)

// Moving a folder into its own parent is a no-op, so pre-select it and let the
// picker ignore that row.
const currentParentPath = computed(() => {
  const idx = props.fromPath.lastIndexOf('/')
  return idx > 0 ? props.fromPath.slice(0, idx) : ''
})

const onPick = (targetPath: string) => {
  emit('confirm', targetPath)
  emit('update:visible', false)
}
</script>

<style scoped lang="less">
.folder-move-dialog {
  max-height: 360px;
  overflow-y: auto;
  padding: 4px 0;
}
</style>
