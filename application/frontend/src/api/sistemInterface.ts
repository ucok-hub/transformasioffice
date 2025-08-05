interface PeriodType {
    code: string; 
    name: string;
}

interface DataUser {
  id: string;
  full_name: string;
  nip: string;
  email: string;
  active_directory: string;
  username: string;
  alamat: string | null;
  lokasi: string;
  gender: string;
  religion: string;
  pos_code: string | null;
  handphone: string;
  tempat_lahir: string;
  dob: string;
  direktorat: string;
  departemen: string;
  jabatan: string;
  fungsi_bidang: string;
  posisi: string;
  hak_akses: string;
  status: string;
  kd_jabatan: string;
  kd_unit_org: string;
  nm_unit_org: string;
  direksi: string | null;
  nm_biro: string | null;
  kd_bagian: string | null;
  nm_bagian: string | null;
  kd_subbagian: string | null;
  nm_subbagian: string | null;
  kd_fungsi_bidang: string;
  nm_fungsi_bidang: string;
  kd_fungsi_bidang_lvl1: string;
  nm_fungsi_bidang_lvl1: string;
  kd_fungsi_bidang_lvl2: string;
  nm_fungsi_bidang_lvl2: string;
  kd_fungsi_bidang_lvl3: string;
  kd_kantor: string;
  nm_kantor: string;
  cmp_id: string;
  perusahaan: string;
  no_sk: string;
  tgl_sk: string;
  kd_dep: string;
  ntname: string;
  no_spk: string;
  nama_real: string;
  nama_proyek: string;
  jns_organisasi: string;
  fms_app: boolean;
  photo: string;
  photo_url: string;
}

interface DataUserAssignment {
  assignment_id:  number;
	user_id:  number;
	assignment_level: string;
	proyek_id?:  number;
	departemen_id?:  number;
	ap_id?:  number;
	role_id?:  number;
	asg_active: boolean;
	kd_jabatan: string;
	kd_unit_organ:  string;
}

interface DataUserMenu {
	module_id: number;
	submodule_id: number;
	access_level: string;
	autorisasi_level: string;
}

interface menu {
  header?: string;
  title?: string;
  icon?: any;
  to?: string;
  chip?: string;
  BgColor?: string;
  chipBgColor?: string;
  chipColor?: string;
  chipVariant?: string;
  chipIcon?: string;
  children?: menu[];
  disabled?: boolean;
  type?: string;
  subCaption?: string;
  divider?: boolean;
  class?: string;
  extraclass?: string;
  module_id?: number;
  module_code?: string;
  module_name?: string;
  submodule_id?: number;
  submodule_code?: string;
  submodule_name?: string;
  group_name?: string;
}

interface dialog{
  icon?: string;
  title?: string;
  subtitle?: string;
  buttonYes?: boolean;
  buttonYesVal?: string;
  buttonYesText?: string;
  buttonNo?: boolean;
  buttonNoVal?: string;
  buttonNoText?: string;
}

export type { DataUser, DataUserAssignment, DataUserMenu, menu, PeriodType, dialog}