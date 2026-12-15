import { definePreset } from '@primeuix/themes';
import base from '@primeuix/themes/lara/base';
import badge from '@primeuix/themes/lara/badge';
import button from '@primeuix/themes/lara/button';
import checkbox from '@primeuix/themes/lara/checkbox';
import chip from '@primeuix/themes/lara/chip';
import datatable from '@primeuix/themes/lara/datatable';
import datepicker from '@primeuix/themes/lara/datepicker';
import dialog from '@primeuix/themes/lara/dialog';
import iconfield from '@primeuix/themes/lara/iconfield';
import inputnumber from '@primeuix/themes/lara/inputnumber';
import inputtext from '@primeuix/themes/lara/inputtext';
import menu from '@primeuix/themes/lara/menu';
import multiselect from '@primeuix/themes/lara/multiselect';
import paginator from '@primeuix/themes/lara/paginator';
import progressspinner from '@primeuix/themes/lara/progressspinner';
import radiobutton from '@primeuix/themes/lara/radiobutton';
import rating from '@primeuix/themes/lara/rating';
import ripple from '@primeuix/themes/lara/ripple';
import select from '@primeuix/themes/lara/select';
import selectbutton from '@primeuix/themes/lara/selectbutton';
import textarea from '@primeuix/themes/lara/textarea';
import toast from '@primeuix/themes/lara/toast';
import togglebutton from '@primeuix/themes/lara/togglebutton';
import toggleswitch from '@primeuix/themes/lara/toggleswitch';
import virtualscroller from '@primeuix/themes/lara/virtualscroller';

// @primeuix/themes/lara は全 90 コンポーネント分のトークンを含み、初期表示の JS を大きくする。
// nuxt.config の primevue.components.include に挙げたコンポーネントと、それらが内部で使う
// コンポーネント (SelectButton → ToggleButton、MultiSelect → Chip・IconField など) の分だけ読み込む。
// include にコンポーネントを追加したら、ここにも対応するトークンを追加すること。
const Lara = {
  ...base,
  components: {
    badge,
    button,
    checkbox,
    chip,
    datatable,
    datepicker,
    dialog,
    iconfield,
    inputnumber,
    inputtext,
    menu,
    multiselect,
    paginator,
    progressspinner,
    radiobutton,
    rating,
    ripple,
    select,
    selectbutton,
    textarea,
    toast,
    togglebutton,
    toggleswitch,
    virtualscroller,
  },
};

// primary の値は assets/style/global.css の --app-primary-* と揃える (PrimeVue を外すまでの二重管理)
export const BrandPreset = definePreset(Lara, {
  semantic: {
    primary: {
      50: '#fff3f3',
      100: '#ffdede',
      200: '#ffb3b3',
      300: '#f46e6e',
      400: '#df4b4b',
      500: '#b12929',
      600: '#9b2323',
      700: '#821d1d',
      800: '#6e1818',
      900: '#551212',
      950: '#3c0a0a',
    },
  },
});

// @primevue/nuxt-module の importTheme で読み込む。nuxt.config の options.theme に直接書くと
// プリセット全体が runtimeConfig として index.html に埋め込まれてしまう。
export default {
  preset: BrandPreset,
  options: {
    darkModeSelector: false,
  },
};
