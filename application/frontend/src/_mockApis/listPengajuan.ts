import mock from './mockAdapter';

import type { ListPengajuan } from "@/api/pengajuan"

const pengajuan: ListPengajuan[] = [
  { 
    id: 1,
    tgl_pengajuan: '27-07-2025',
    nama: 'agung',
    unit_kerja: 'IT',
    tgl_target: '31-12-2025',
    stage: 'L0'
  },
  { 
    id: 2,
    tgl_pengajuan: '27-07-2025',
    nama: 'agung',
    unit_kerja: 'IT',
    tgl_target: '31-12-2025',
    stage: 'L0'
  },
  { 
    id: 3,
    tgl_pengajuan: '27-07-2025',
    nama: 'agung',
    unit_kerja: 'IT',
    tgl_target: '31-12-2025',
    stage: 'L0'
  },
  { 
    id: 4,
    tgl_pengajuan: '27-07-2025',
    nama: 'agung',
    unit_kerja: 'IT',
    tgl_target: '31-12-2025',
    stage: 'L0'
  },
  { 
    id: 5,
    tgl_pengajuan: '27-07-2025',
    nama: 'agung',
    unit_kerja: 'IT',
    tgl_target: '31-12-2025',
    stage: 'L0'
  },
];

mock.onGet('/api/data/pengajuan/ListPengajuan').reply(() => {
    return [200, pengajuan];
});

export { pengajuan };