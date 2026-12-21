export type BaseMenuItem = {
  label?: string;
  icon?: string;
  route?: string;
  disabled?: boolean;
  command?: () => void;
  items?: BaseMenuItem[];
};

export type BaseDataTableColumn = { field: string; header: string; sortable?: boolean };
