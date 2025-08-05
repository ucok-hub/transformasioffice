export interface menu {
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
