interface ListPengajuan {
    id:  number;
	tgl_pengajuan?:  string;
	nama?: string;
	unit_kerja?:  string;
	tgl_target?:  string;
	stage?:  string;
}

interface DetailPengajuan {
	id: number;
	nip?: string;
	nama?: string;
	unit_kerja?: string;
	nama_inisiatif: string;
	desk_inisiatif: string;
	latar_belakang: string;
}

export type { ListPengajuan, DetailPengajuan}