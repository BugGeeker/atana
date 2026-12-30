import type { App, Plugin } from 'vue'
import GkButton from './GkButton.vue'
import GkInput from './GkInput.vue'
import GkSelect from './GkSelect.vue'
import GkSelectOption from './GkSelectOption.vue'
import GkCheckbox from './GkCheckbox.vue'
import GkCheckboxGroup from './GkCheckboxGroup.vue'
import GkRadio from './GkRadio.vue'
import GkRadioGroup from './GkRadioGroup.vue'
import GkTag from './GkTag.vue'
import GkBadge from './GkBadge.vue'
import GkDropdownMenu from './GkDropdownMenu.vue'
import GkDialog from './GkDialog.vue'
import GkConfirm from './GkConfirm.vue'
import GkSwitch from './GkSwitch.vue'

export {
  GkButton,
  GkInput,
  GkSelect,
  GkSelectOption,
  GkCheckbox,
  GkCheckboxGroup,
  GkRadio,
  GkRadioGroup,
  GkTag,
  GkBadge,
  GkDropdownMenu,
  GkDialog,
  GkConfirm,
  GkSwitch,
}
export type { GkSelectEntry, GkSelectGroup, GkSelectItem, GkSelectValue } from './GkSelect.vue'

const components = {
  'gk-button': GkButton,
  'gk-input': GkInput,
  'gk-select': GkSelect,
  'gk-select-option': GkSelectOption,
  'gk-checkbox': GkCheckbox,
  'gk-checkbox-group': GkCheckboxGroup,
  'gk-radio': GkRadio,
  'gk-radio-group': GkRadioGroup,
  'gk-tag': GkTag,
  'gk-badge': GkBadge,
  'gk-dropdown-menu': GkDropdownMenu,
  'gk-dialog': GkDialog,
  'gk-confirm': GkConfirm,
  'gk-switch': GkSwitch,
}
const GeekUI: Plugin = {
  install(app: App) {
    Object.entries(components).forEach(([name, component]) => app.component(name, component))
  },
}
export default GeekUI
export { GeekUI }
