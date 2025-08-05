import mock from './mockAdapter';

import type { menu } from "@/api/siderbarItem"

const sidebarItem: menu[] = [
  { 
    header: 'Header', //untuk header
    title: "",
    icon: '',
    BgColor: '',
    disabled: false,
    subCaption: '',
    chip: '',
    chipIcon: '',
    chipColor: '',
    chipBgColor: '',
    chipVariant: '', //flat, outlined
    to: "/",
    type: '',
    children: []
  },
  {
    header: '', //untuk header
    title: "Dashboard",
    icon: "screencast-2-linear",
    BgColor: "primary",
    disabled: false,
    subCaption: '',
    chip: '',
    chipIcon: '',
    chipColor: '',
    chipBgColor: '',
    chipVariant: '', //flat, outlined
    to: "/pengajuan-all",
    type: '',
    children: []
  }
];

mock.onGet('/api/data/navMenu/sidebarItem').reply(() => {
    return [200, sidebarItem];
});

export { sidebarItem };