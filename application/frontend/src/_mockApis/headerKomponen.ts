import mock from './mockAdapter';

import type { komponenheader } from "@/api/komponenHeader"

const komponenHeader: komponenheader[] = [
  {
    "order_no": 1,
    "header_id": 55,
    "header_name": "Nilai",
    "header_code": "HNC01",
    "scope_id": "KONS",
    "submodule_id": "NERACA",
    "is_active": true,
    "is_editable": true,
    "is_formula": false,
    "formula": "",
    "formula_detail": ""
  }
];

mock.onGet('/api/data/headerKomponen/komponenHeader').reply(() => {
    return [200, komponenHeader];
});

export { komponenHeader };